//go:build !arm64 && !amd64

package p130

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p129"
	"unsafe"
)

func Fn305(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, L, N, g, O, h, P, i, Q, j, R, k, S, l, T, n int32
	var U, c, o, V, d, p, W int32
	var q, X, r, s, t, Y, u, v, w, Z, x, y, z, aa, A, B int64
	var C, ab, D, E, F, ac, G, H, I, ad, J, K, e, ae, f int64
	b = Fn307(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch N - 1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	default:
	}
a:
	return
b:
	return
j:
	d = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = p
	if l4 == 0 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = l1
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = W
	goto a
i:
	c = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = o
	if l4 == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = l2
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = V
	ae = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = ae + (l1-base.I64_extend_i32_u(base.B2i32(0 < l1)))*7
	return
h:
	n = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	I = *(*int64)(unsafe.Add(a, uint32(n)+72))
	ad = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	J = l1 * ad
	K = I + J
	*(*int64)(unsafe.Add(a, uint32(n)+72)) = K
	if base.B2i32(J < 0) == base.B2i32(K < I) {
		goto a
	}
	Fn294(m, l3, 550, 8846189)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	return
g:
	l = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	F = *(*int64)(unsafe.Add(a, uint32(l)+80))
	ac = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	G = l1 * ac
	H = F + G
	*(*int64)(unsafe.Add(a, uint32(l)+80)) = H
	if base.B2i32(G < 0) == base.B2i32(H < F) {
		goto a
	}
	Fn294(m, l3, 550, 8846189)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	C = *(*int64)(unsafe.Add(a, uint32(k)+88))
	ab = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	D = l1 * ab
	E = C + D
	*(*int64)(unsafe.Add(a, uint32(k)+88)) = E
	if base.B2i32(D < 0) == base.B2i32(E < C) {
		goto a
	}
	Fn294(m, l3, 550, 8846189)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	z = *(*int64)(unsafe.Add(a, uint32(j)+96))
	aa = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	A = l1 * aa
	B = z + A
	*(*int64)(unsafe.Add(a, uint32(j)+96)) = B
	if base.B2i32(A < 0) == base.B2i32(B < z) {
		goto a
	}
	Fn294(m, l3, 550, 8846189)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	w = *(*int64)(unsafe.Add(a, uint32(i)+104))
	Z = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	x = l1 * Z
	y = w + x
	*(*int64)(unsafe.Add(a, uint32(i)+104)) = y
	if base.B2i32(x < 0) == base.B2i32(y < w) {
		goto a
	}
	Fn294(m, l3, 550, 8846189)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	t = *(*int64)(unsafe.Add(a, uint32(h)+112))
	Y = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	u = l1 * Y
	v = t + u
	*(*int64)(unsafe.Add(a, uint32(h)+112)) = v
	if base.B2i32(u < 0) == base.B2i32(v < t) {
		goto a
	}
	Fn294(m, l3, 550, 8846189)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	return
k:
	g = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	q = *(*int64)(unsafe.Add(a, uint32(g)+120))
	X = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	r = l1 * X
	s = q + r
	*(*int64)(unsafe.Add(a, uint32(g)+120)) = s
	if base.B2i32(r < 0) == base.B2i32(s < q) {
		goto a
	}
	Fn294(m, l3, 550, 8846189)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	return
n:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	goto o
l:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = f
	goto m
}
func Fn1673(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, R, w, S, x, y, q, z, A, b, r, l, c, s, d, n int32
	var B, C, T, U, V, W, D, e, X, Y, Z, E, aa, F, f, ab int32
	var ac, ad, G, H, ae, I, af, J, K, g, ag, ah, ai, L, t, aj int32
	var ak, h, i, N, al, am, u, an, ao, ap, o, v, aq, ar, j, as int32
	var at, au, av, O, aw, p, ax, ay, k, az, P int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1132
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch Q {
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
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	return 0
c:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = k
	return P
a:
	h = l1
j:
	i = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if i == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)+8))
	switch ax - 1 {
	case 0, 2:
		h = i
		goto j
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1127
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(ay))) = i
	return i
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = Fn1665(m, l0, l1, t)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if t == 0 {
		goto a
	}
	if aj != 0 {
		k = t
		goto c
	}
	goto a
g:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if H != 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = ae
m:
	af = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if G == af {
		goto n
	}
	J = 24
o:
	K = *(*int32)(unsafe.Add(a, uint32(J+G)))
	if K == 0 {
		goto a
	}
	g = K
p:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ag == 1 {
		goto q
	}
r:
	L = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if L != 0 {
		g = L
		goto p
	}
	goto a
h:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = aa
s:
	f = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if f == 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ab != 1 {
		F = f
		goto s
	}
	ac = Fn1665(m, l0, l1, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac == 0 {
		goto a
	}
	k = f
	goto c
i:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if D == 0 {
		goto a
	}
	e = D
t:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if X == 1 {
		goto u
	}
v:
	E = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if E != 0 {
		e = E
		goto t
	}
	goto a
e:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if w != 0 {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = S
x:
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	q = R
y:
	z = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if z != 0 {
		goto z
	}
	A = 0
A:
	r = z
	c = q
	d = A
	b = r
	l = c
	s = d
d:
	if s == 0 {
		goto B
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if T != 1 {
		goto C
	}
	U = Fn1665(m, l0, l1, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U == 0 {
		q = b
		goto y
	}
	k = b
	goto c
w:
	x = w
	goto x
z:
	A = 1
	goto A
D:
	r = B
	c = n
	d = 1
	b = r
	l = c
	s = d
	goto d
B:
	if l == y {
		goto a
	}
	n = l
E:
	B = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if B != 0 {
		goto D
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if C != y {
		n = C
		goto E
	}
	goto a
C:
	c = b
	d = 0
	l = c
	s = d
	goto d
b:
	return 0
u:
	Y = Fn1665(m, l0, l1, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		k = e
		goto c
	}
	goto v
l:
	I = H
	goto m
n:
	J = 12
	goto o
q:
	ah = Fn1665(m, l0, l1, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah != 0 {
		k = g
		goto c
	}
	goto r
k:
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	al = *(*int32)(unsafe.Add(a, uint32(N)+48))
	am = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if am == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1127
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if v != 0 {
		goto G
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = Fn2968(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = j
	at = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = at
	au = *(*int32)(unsafe.Add(a, uint32(N)+48))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	O = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = O
	aw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aw
	p = j
H:
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = p
	return p
F:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if an != 0 {
		ao = *(*int32)(unsafe.Add(a, uint32(u)+4))
		*(*int32)(unsafe.Add(a, uint32(l0))) = ao
		ap = *(*int32)(unsafe.Add(a, uint32(u)))
		return ap
	}
	return 0
G:
	aq = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aq
	p = v
	goto H
}
func Fn1916(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, b, J, w, K, e, L, f, c, N, O, g, P, x, Q, j int32
	var k, y, z, A, h, B, i, C, R, l, S, T, U, n, V, W int32
	var X, Y, D, Z, o, aa, ab, ac, ad, E, ae, p, af, ag, ah, ai int32
	var F, aj, q, ak, r, al, s, am, an, t, ao, G, d, u, ap, aq int32
	var ar, as, at, H, v int32
	I = m.G0
	b = I - 48
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != 4 {
		goto k
	}
	f = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 8 {
		goto l
	}
	l = c
m:
	if l == 0 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9530(m, 3, 1, T+16, 0, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
k:
	w = 4
	Fn9529(m, w, w)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = 0
	Fn9530(m, 1, e, e, e, e)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto b
	}
a:
	return
d:
	n = l0 - -64
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if V == 4 {
		goto o
	}
	X = Fn9553(m, n, b+44, 2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto f
	}
	D = 0
	Fn9530(m, 9, 2, D, D, n)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
l:
	if c == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if g == c {
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if P&1 != 0 {
		goto p
	}
	A = g
q:
	h = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(h == c)
	if h == c {
		i = B
		goto e
	}
	if h != 0 {
		A = h
		goto q
	}
	i = B
e:
	C = i
r:
	if C != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	l = R
	goto m
p:
	x = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if x == 0 {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+288))
	j = Q
	k = x - 1
t:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	z = base.B2i32(y == c)
	if y == c {
		i = z
		goto e
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto t
	}
	i = z
	goto e
s:
	C = 0
	goto r
n:
	Fn9530(m, 9, 1, 0, 18, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
f:
	o = l0 + 80
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aa == 4 {
		goto u
	}
	ac = Fn9553(m, o, b+40, 3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto g
	}
	E = 0
	Fn9530(m, 9, 3, E, E, o)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
o:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	goto f
g:
	p = l0 + 96
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if af == 4 {
		goto v
	}
	ah = Fn9553(m, p, b+36, 4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto h
	}
	F = 0
	Fn9530(m, 9, 4, F, F, p)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
u:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	goto g
h:
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 256 <= uint32(q) {
		goto w
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 256 <= uint32(r) {
		goto x
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if 256 <= uint32(s) {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(an-8)))
	ao = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[1])))
	if ao == 0 {
		goto z
	}
	v = r<<8 + q<<16 + s
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	goto b
v:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	goto h
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = 255
	Fn9538(m, 2, 9238263, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 255
	Fn9538(m, 3, 9238263, b+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 255
	Fn9538(m, 4, 9238263, b+32)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
z:
	G = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if 0 < G {
		goto A
	}
j:
	v = -1
	goto i
A:
	d = t + 6200
	u = 0
B:
	ap = *(*int32)(unsafe.Add(a, uint32(d-3112)))
	if ap != 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d-6184)))
	if aq != q {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d-5160)))
	if ar != r {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(d-4136)))
	if as != s {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if at == 0 {
		v = u
		goto i
	}
c:
	H = u + 1
	if G != H {
		d = d + 4
		u = H
		goto B
	}
	goto j
	goto j
}
func Fn2328(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aH, b, o, aI, aJ, aK, J, aL, K, aM, aN, d, e, aO, aP, aQ int32
	var L, aR, N, aS, O, P, p, aT, aU, Q, y, f, g, z, R, aV int32
	var aW, aX, S, aY, T, aZ, U, V, q, a0, a1, W, A, h, i, B int32
	var X, a2, a3, a4, Y, a5, Z, a6, aa, ab, r, a7, a8, ac, C, s int32
	var j, D, ad, a9, ba, bb, ae, bc, af, bd, ag, ah, t, be, bf, ai int32
	var E, k, l, u, aj, bg, bh, bi, ak, bj, al, bk, am, an, v, bl int32
	var bm, ao, F, n, bn, bo, bp, bq, ap, br, bs, aq, ar, bt, bu, bv int32
	var bw, c, bx, as, by, bz, bA, bB, at, bC, bD, au, av, w, aw, bE int32
	var ax, ay, az, bF, bG, G, bH, bI, bJ, aA, bK, bL, aB, bM, bN, H int32
	var aC, aD, x, bO, bP, bQ, aE, bR, I, aF, bS, aG, bT, bU, bV, bW int32
	_, _, _, _, _, _ = aM, br, bt, by, bC, bM
	aH = m.G0
	b = aH - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	aJ = Fn9565(m, aI, 8745616, b+32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == -1 {
		goto b
	}
	J = o - 12
	aL = *(*int32)(unsafe.Add(a, uint32(J)))
	if aL != 0 {
		goto s
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = 0
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aO&4 != 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N+(aS|e)<<2)))
	if O == -1 {
		y = e
		goto d
	}
	P = O
u:
	p = P + N
	aT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aT != e {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aU != 0 {
		goto i
	}
	f = p
j:
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	z = 1
	R = 0
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aV&4 != 0 {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T+(aZ|z)<<2)))
	if U == -1 {
		A = R
		goto e
	}
	V = U
w:
	q = V + T
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if a0 != z {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if a1 != 0 {
		goto k
	}
	h = q
l:
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	B = 2
	X = 0
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if a2&4 != 0 {
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+(a6|B)<<2)))
	if aa == -1 {
		C = X
		goto f
	}
	ab = aa
y:
	r = ab + Z
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if a7 != B {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if a8 != 0 {
		goto m
	}
	s = r
n:
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	D = 3
	ad = 0
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if a9&4 != 0 {
		goto z
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af+(bd|D)<<2)))
	if ag == -1 {
		E = ad
		goto g
	}
	ah = ag
A:
	t = ah + af
	be = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if be != D {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if bf != 0 {
		goto o
	}
	k = t
p:
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	u = 4
	aj = 0
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if bg&u != 0 {
		goto B
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(l)+12))
	am = *(*int32)(unsafe.Add(a, uint32(al+(bk|u)<<2)))
	if am == -1 {
		F = aj
		goto h
	}
	an = am
C:
	v = an + al
	bl = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bl != u {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if bm != 0 {
		goto q
	}
	n = v
r:
	if f == 0 {
		goto c
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bn != 6 {
		goto c
	}
	if k == 0 {
		goto c
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if bo != 4 {
		goto c
	}
	if h == 0 {
		goto c
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bp != 4 {
		goto c
	}
	if s == 0 {
		goto c
	}
	if n == 0 {
		goto c
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if bq == 7 {
		goto D
	}
c:
	ap = 0
	br = Fn9987(m, ap, 8998202, ap)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
s:
	K = 0
	aM = Fn9987(m, K, 8492155, K)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
d:
	f = y
	goto j
t:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(e) < uint32(aP) {
		goto E
	}
F:
	f = 0
	goto j
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	L = aQ + 0
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if aR != 0 {
		y = L
		goto d
	}
	goto F
G:
	y = e
	goto d
i:
	Q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if Q != -1 {
		P = Q
		goto u
	}
	goto G
e:
	h = A
	goto l
v:
	aW = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(z) < uint32(aW) {
		goto H
	}
I:
	h = 0
	goto l
H:
	aX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	S = aX + 16
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if aY != 0 {
		A = S
		goto e
	}
	goto I
J:
	A = R
	goto e
k:
	W = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if W != -1 {
		V = W
		goto w
	}
	goto J
f:
	s = C
	goto n
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(B) < uint32(a3) {
		goto K
	}
L:
	s = 0
	goto n
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Y = a4 + 32
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if a5 != 0 {
		C = Y
		goto f
	}
	goto L
M:
	C = X
	goto f
m:
	ac = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ac != -1 {
		ab = ac
		goto y
	}
	goto M
g:
	k = E
	goto p
z:
	ba = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(D) < uint32(ba) {
		goto N
	}
O:
	k = 0
	goto p
N:
	bb = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ae = bb + 48
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if bc != 0 {
		E = ae
		goto g
	}
	goto O
P:
	E = ad
	goto g
o:
	ai = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ai != -1 {
		ah = ai
		goto A
	}
	goto P
h:
	n = F
	goto r
B:
	bh = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(u) < uint32(bh) {
		goto Q
	}
R:
	n = 0
	goto r
Q:
	bi = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ak = bi + 64
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	if bj != 0 {
		F = ak
		goto h
	}
	goto R
S:
	F = aj
	goto h
q:
	ao = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ao != -1 {
		an = ao
		goto C
	}
	goto S
D:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if aq&1 != 0 {
		goto T
	}
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	c = Fn11259(m, 25538200, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if c == 0 {
		goto U
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bA == 0 {
		goto V
	}
	au = o - 16
	*(*int32)(unsafe.Add(a, uint32(au))) = c
	av = *(*int32)(unsafe.Add(a, uint32(c)+40))
	w = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if w != 0 {
		goto W
	}
	bF = Fn9498(m, 1, av)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	G = bF
X:
	*(*int32)(unsafe.Add(a, uint32(J))) = G
	*(*int32)(unsafe.Add(a, uint32(o-8))) = aq
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.T0[bH].(func(*base.Module, int32, int32))(m, G, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aA = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, au, bv, s)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if aA != 0 {
		goto Y
	}
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn9573(m, o, bV)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
T:
	ar = 0
	bt = Fn9987(m, ar, 8895746, ar)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
U:
	as = 0
	by = Fn9987(m, as, 8697281, as)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
V:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bB
	at = 0
	bC = Fn10008(m, at, at, 8895703, b)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
W:
	aw = Fn9498(m, 1, w+av)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ax = 1
	ay = w - aw&(w-ax)
	az = aw + ay
	*(*uint8)(unsafe.Add(a, uint32(az-ax))) = uint8(ay)
	G = az
	goto X
Y:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bL
	aB = 0
	bM = Fn10008(m, aB, aB, 9244325, b+16)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aC = H - 16
	aD = H - 12
	x = *(*int32)(unsafe.Add(a, uint32(aD)))
	if x != 0 {
		goto Z
	}
aa:
	I = H - 4
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	if aF == 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aC)))
	aG = *(*int32)(unsafe.Add(a, uint32(bS)+36))
	if aG != 0 {
		goto ab
	}
ac:
	bT = *(*int32)(unsafe.Add(a, uint32(I)))
	Fn9443(m, bT)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	goto b
Z:
	bO = *(*int32)(unsafe.Add(a, uint32(aC)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+48))
	if bP != 0 {
		goto ad
	}
	aE = x
ae:
	Fn9443(m, aE)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	goto aa
ad:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(x-1))))
	aE = x - bQ
	goto ae
ab:
	base.MemoryFill(m, aF, int32(0), aG)
	goto ac
}
func Fn2346(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, G, b, H, I, J, K, u, k, L, l, N, n, O, o, p int32
	var P, v, Q, w, x, q, R, S, y, T, z, U, V, W, d, r int32
	var X, c, e, Y, Z, aa, h, ab, ac, f, ad, A, B, C, D, ae int32
	var af, s, i, ag, E, j, ah, ai, F, aj, g int32
	t = 0
	G = m.G0
	b = G - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+59)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 59
	J = Fn9565(m, I, 9288973, b+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != -1 {
		goto i
	}
j:
	m.G0 = b + 80
	return
a:
	return
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(P) < 64 {
		w = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 64
	v = 2
	Fn8929(m, 0, v, 8518263, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = v
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto j
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	q = *(*int32)(unsafe.Add(a, uint32(x)+12))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	if R == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	y = q
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	z = Fn2347(m, b+48, x+16, q, T, y, w)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn2345(m, z, 20813664, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if z != 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	r = 0
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(d+X)+16)) = uint8(r)
	c = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c == r {
		i = r
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(Y) <= uint32(e) {
		goto n
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Z&64 != 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa != 1 {
		goto f
	}
	h = Fn9495(m, c, 1, e, 24)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ac & -513
	s = h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	i = s
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ag&64 != 0 {
		goto o
	}
	E = 262
p:
	g = E
	goto b
k:
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if k != 0 {
		goto q
	}
r:
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	if l != 0 {
		goto s
	}
t:
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	if n != 0 {
		goto u
	}
v:
	o = 9165880
h:
	p = o
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	w = p
	goto c
q:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if L != 0 {
		p = k
		goto w
	}
	goto r
s:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if N != 0 {
		o = l
		goto h
	}
	goto t
u:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if O != 0 {
		o = n
		goto h
	}
	goto v
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	y = S
	goto m
d:
	j = 2
	if d == 0 {
		g = j
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ah&64 != 0 {
		g = j
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	F = ai - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		g = j
		goto b
	}
	Fn9443(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	g = j
	goto b
n:
	i = c
	goto e
f:
	f = Fn9490(m, e&-8+24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(A) {
		goto x
	}
	B = A
y:
	C = B + 1
	if C != 0 {
		goto z
	}
A:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ae&64 != 0 {
		s = f
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = af - 1
	s = f
	goto g
x:
	B = e
	goto y
z:
	D = 16
	base.MemoryCopy(m, f+D, c+D, C)
	goto A
o:
	E = 6
	goto p
}
func Fn2471(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, h, j, s, k, t, i, u, v, l, w, x, n, o, p, q int32
	var y, z, A, b, B, C, D, c, E, F, d, G, H, e, I, J int32
	var K, f, L, N, O, g, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab int64
	r = m.G0
	h = r - 16
	m.G0 = h
	j = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != j {
		goto d
	}
	i = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 4 {
		goto e
	}
	l = 1
	w = Fn9553(m, i, h+12, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto c
	}
	n = l
	o = i
	p = 9
f:
	q = 0
	Fn9530(m, p, n, q, q, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = h + 16
	return
c:
	Fn2376(m, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	switch A {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	default:
	}
	Fn9538(m, 1, 8470292, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	k = 1
	Fn9529(m, k, k)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		n = 0
		o = 0
		p = j
		goto f
	}
a:
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	goto c
l:
	g = Fn9465(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	ab = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ab
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = R
	goto b
k:
	f = Fn9465(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	aa = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aa
	O = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = O
	goto b
j:
	e = Fn9465(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	Z = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Z
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = K
	goto b
i:
	d = Fn9466(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	X = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = X
	Y = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Y
	goto b
h:
	c = Fn9465(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	V = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = V
	W = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(c)+22)) = W
	goto b
g:
	b = Fn9466(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	T = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	D = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(D)
	goto b
}
func Fn2806(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, aA, b, aB, S, h, T, U, V, W, X, j, Y, Z, aa, ab int32
	var k, E, ac, x, y, F, aC, ad, l, n, aD, ae, aE, f, aF, i int32
	var af, ag, ah, ai, aj, o, ak, al, am, an, p, G, g, aG, aH, c int32
	var aI, aJ, ao, aK, ap, H, aq, ar, z, as, I, aL, q, aM, at, aN int32
	var J, aO, aP, A, aQ, K, e, aR, aS, aT, aU, aV, au, B, L, aW int32
	var r, aX, av, aY, N, aZ, a0, s, O, P, a1, a2, a3, a4, a5, aw int32
	var C, Q, a6, t, a7, ax, a8, R, a9, ba, u, v, D, bb, bc, ay int32
	var bd, w, be, bf, bg, bh, bi, az, bj int32
	_, _ = aS, a2
	d = 0
	aA = m.G0
	b = aA - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	aB = Fn28015(m, l2, 8789122)
	a = m.M
	if aB == d {
		goto t
	}
	aG = Fn2788(m, l0, l2, b+24, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	c = aG
u:
	aI = Fn28015(m, l2, 8789122)
	a = m.M
	if aI == 0 {
		goto v
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aK = Fn28015(m, l2, 8470767)
	a = m.M
	if aK != 0 {
		goto w
	}
	ap = ao
x:
	H = 0
	if c == H {
		v = H
		goto h
	}
	if ap <= 0 {
		v = H
		goto h
	}
	aq = c + 16
	ar = 9006626
	z = b + 28
	if aq != 0 {
		I = aq
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	if as != 0 {
		I = as
		goto o
	}
	A = 0
i:
	aQ = Fn28022(m, l2)
	a = m.M
	K = aQ + 12
	e = Fn9490(m, K)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	aS = Fn9116(m, e, K, 8951033, b+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn28022(m, e)
	a = m.M
	Fn9582(m, l1, e, aU, A)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	au = 9006626
	B = b + 28
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if L != 0 {
		goto y
	}
	s = 0
j:
	if s == 0 {
		D = e
		goto z
	}
	O = s
	P = 1
A:
	a1 = Fn28022(m, O)
	a = m.M
	if uint32(a1) < 2 {
		v = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	a2 = Fn9116(m, e, K, 8951033, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn28022(m, e)
	a = m.M
	Fn9582(m, l1, e, a4, O)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	aw = 9006626
	C = b + 28
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if Q != 0 {
		goto B
	}
	u = 0
k:
	if u != 0 {
		O = u
		P = P + 1
		goto A
	}
	v = e
h:
	if c == 0 {
		w = v
		goto l
	}
	D = v
z:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bb&64 != 0 {
		w = D
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = bc - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		w = D
		goto l
	}
	Fn9443(m, c)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	w = D
l:
	if w == 0 {
		goto b
	}
	Fn9443(m, w)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
t:
	if l0 == 0 {
		g = d
		goto c
	}
	S = Fn28022(m, l0)
	a = m.M
	if S == 0 {
		g = d
		goto c
	}
	if l0 == 0 {
		goto d
	}
	h = Fn28022(m, l0)
	a = m.M
	if h == 0 {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if base.B2i32(T != 95)&base.B2i32(T != 45) != 0 {
		goto p
	}
	if uint32(h) < 3 {
		goto p
	}
	U = 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if V == 45 {
		k = U
		goto f
	}
	if V != 95 {
		goto q
	}
	k = U
f:
	E = k
C:
	if E < 0 {
		g = d
		goto c
	}
	ac = l0
	x = E
	y = S
D:
	F = ac + x
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aC|32 == 120 {
		goto E
	}
	if uint32(y) <= uint32(x+1) {
		g = d
		goto c
	}
	f = F + 1
	aF = Fn28022(m, f)
	a = m.M
	if f == 0 {
		goto e
	}
	i = Fn28022(m, f)
	a = m.M
	if i == 0 {
		goto e
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(af != 95)&base.B2i32(af != 45) != 0 {
		goto r
	}
	if uint32(i) < 3 {
		goto r
	}
	ag = 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if ah == 45 {
		p = ag
		goto g
	}
	if ah != 95 {
		goto s
	}
	p = ag
g:
	G = p
F:
	if 0 <= G {
		ac = f
		x = G
		y = aF
		goto D
	}
	g = d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	c = g
	goto u
d:
	k = -1
	goto f
q:
	W = 0
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if X == 45 {
		k = W
		goto f
	}
	if X == 95 {
		k = W
		goto f
	}
	if h == 2 {
		goto d
	}
	j = 2
G:
	Y = l0 + j
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if base.B2i32(Z != 95)&base.B2i32(Z != 45) != 0 {
		goto m
	}
	if uint32(h) <= uint32(j+2) {
		goto m
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Y+2))))
	if base.B2i32(aa != 95)&base.B2i32(aa != 45) != 0 {
		goto m
	}
	E = j + 1
	goto C
p:
	if h == 1 {
		goto d
	}
	goto q
m:
	ab = j + 1
	if h != ab {
		j = ab
		goto G
	}
	goto d
E:
	ad = x + 2
	if y == ad {
		g = d
		goto c
	}
	l = y - ad
	n = Fn9490(m, l&-8+24)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	ae = n + 16
	if l != 0 {
		goto H
	}
I:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l+ae))) = uint8(aE)
	g = n
	goto c
a:
	return
H:
	base.MemoryCopy(m, ae, F+2, l)
	goto I
e:
	p = -1
	goto g
s:
	ai = 0
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if aj == 45 {
		p = ai
		goto g
	}
	if aj == 95 {
		p = ai
		goto g
	}
	if i == 2 {
		goto e
	}
	o = 2
J:
	ak = f + o
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if base.B2i32(al != 95)&base.B2i32(al != 45) != 0 {
		goto n
	}
	if uint32(i) <= uint32(o+2) {
		goto n
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(ak+2))))
	if base.B2i32(am != 95)&base.B2i32(am != 45) != 0 {
		goto n
	}
	G = o + 1
	goto F
r:
	if i == 1 {
		goto e
	}
	goto s
n:
	an = o + 1
	if i != an {
		o = an
		goto J
	}
	goto e
w:
	if ao == 1 {
		goto K
	}
	if c == 0 {
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bh&64 != 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	az = bi - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ap = aJ
	goto x
o:
	aL = Fn28029(m, I, ar)
	a = m.M
	q = aL + I
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aM == 0 {
		goto L
	}
	aN = Fn28017(m, q, ar)
	a = m.M
	J = aN + q
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aO != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	A = q
	goto i
L:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = at
	A = at
	goto i
M:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
	A = q
	goto i
y:
	aW = Fn28029(m, L, au)
	a = m.M
	r = aW + L
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aX == 0 {
		goto N
	}
	aY = Fn28017(m, r, au)
	a = m.M
	N = aY + r
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aZ != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	s = r
	goto j
N:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = av
	s = av
	goto j
O:
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
	s = r
	goto j
B:
	a6 = Fn28029(m, Q, aw)
	a = m.M
	t = a6 + Q
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a7 == 0 {
		goto P
	}
	a8 = Fn28017(m, t, aw)
	a = m.M
	R = a8 + t
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if a9 != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	u = t
	goto k
P:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = ax
	u = ax
	goto k
Q:
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
	u = t
	goto k
K:
	bf = Fn28022(m, l2)
	a = m.M
	Fn9581(m, l1, l2, bf, c)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2842(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, W, d, X, z, A, Y, s, Z, aa, B, C, ab, D, E, F int32
	var G, ac, t, p, ad, i, H, ae, I, J, K, q, af, e, c, ag int32
	var ah, L, ai, N, u, aj, v, ak, h, al, O, j, am, an, ao, ap int32
	var aq, f, n, ar, as, P, w, at, au, Q, av, aw, ax, ay, az, r int32
	var aA, aB, k, R, b, aC, aD, aE, aF, aG, aH, aI, aJ, S, g, aK int32
	var x, aL, aM, T, U, aN, aO, y, aP, aQ, o, aR, aS, aT, V int32
	var aU int64
	_, _ = ay, aA
	l = 0
	W = m.G0
	d = W - 32
	m.G0 = d
	Fn2376(m, l)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(z-3) <= 4294967293 {
		goto i
	}
	s = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 6 {
		goto j
	}
	B = 1
	C = Fn9547(m, s, B)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if C != 0 {
		t = C
		goto f
	}
	D = 9
	E = 4
	F = s
	G = B
k:
	Fn9530(m, D, G, 0, E, F)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	m.G0 = d + 32
	return
a:
	return
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn2376(m, p-16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(p-8)))
	if i == 0 {
		goto l
	}
	I = t + 16
	J = *(*int32)(unsafe.Add(a, uint32(t)+12))
	K = p - 4
	q = *(*int32)(unsafe.Add(a, uint32(K)))
	af = m.G0
	e = af - 80
	m.G0 = e
	c = p - 12
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag <= 0 {
		goto m
	}
	k = l
n:
	m.G0 = e + 80
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < R {
		goto o
	}
	if z == 1 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if aR != 0 {
		goto p
	}
	Fn11806(m, o+8)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = k
g:
	if k != 0 {
		goto q
	}
	V = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V
	goto d
i:
	A = 1
	Fn9529(m, A, 2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	D = A
	E = l
	F = l
	G = l
	goto k
j:
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	t = aa
	goto f
l:
	H = 0
	Fn11878(m, H, 8605265, H)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto d
m:
	if J < 0 {
		goto s
	}
	L = J
t:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	aU = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = aU
	Fn26716(m, e+16, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	N = e + 16
	u = 0
	aj = m.G0
	v = aj - 176
	m.G0 = v
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak <= u {
		goto u
	}
v:
	n = 0
h:
	if n == 0 {
		r = u
		goto e
	}
	if q != 0 {
		goto w
	}
	Q = Fn25109(m, v+8)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn25095(m, n, N, Q, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn25111(m, Q)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	r = aw
e:
	m.G0 = v + 176
	aA = Fn26714(m, e+16)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	k = r
	goto n
s:
	ah = Fn28022(m, I)
	a = m.M
	L = ah
	goto t
u:
	if i == 0 {
		goto x
	}
	h = 3
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if al != 944111087 {
		f = h
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if O == 0 {
		n = i
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(O)))
	if j == 0 {
		f = h
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if am != 944111087 {
		f = h
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if an != 2 {
		f = h
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	if ao != 0 {
		f = h
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	if ap != 0 {
		f = h
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+7)))
	if aq == 0 {
		n = i
		goto h
	}
	f = h
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	goto v
x:
	f = 1
	goto b
w:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar <= 0 {
		goto y
	}
z:
	w = 0
A:
	if w == 0 {
		r = u
		goto e
	}
	at = Fn25095(m, n, N, w, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	r = at
	goto e
y:
	if q != 0 {
		goto B
	}
	P = 1
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	goto z
B:
	as = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if as == 657779934 {
		w = q
		goto A
	}
	P = 3
	goto C
o:
	*(*int32)(unsafe.Add(a, _consts[18])) = R
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(b) <= 31 {
		goto D
	}
	if uint32(b+128) <= 8 {
		goto E
	}
	if uint32(b-65536) <= 34 {
		goto F
	}
	if uint32(b-65792) <= 32 {
		goto G
	}
	if uint32(b-66048) <= 13 {
		goto H
	}
	if uint32(b-66304) <= 21 {
		goto I
	}
	if uint32(b-66560) <= 8 {
		goto J
	}
	if b&-2 == 66816 {
		goto K
	}
	S = 9007263
L:
	g = S
c:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	Fn8929(m, 0, 2, 8580322, d+16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(K)))
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if aL <= 0 {
		goto M
	}
N:
	U = 0
O:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN <= 0 {
		goto P
	}
	y = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = y
	if y != k {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto d
D:
	aC = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[19])))
	g = aC
	goto c
E:
	aD = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[20])))
	g = aD
	goto c
F:
	aE = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[21])))
	g = aE
	goto c
G:
	aF = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[22])))
	g = aF
	goto c
H:
	aG = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[23])))
	g = aG
	goto c
I:
	aH = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[24])))
	g = aH
	goto c
J:
	aI = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[25])))
	g = aI
	goto c
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[26])))
	S = aJ
	goto L
M:
	if x != 0 {
		goto T
	}
	T = 1
U:
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	goto N
T:
	aM = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if aM == 657779934 {
		U = x
		goto O
	}
	T = 3
	goto U
P:
	aO = *(*int32)(unsafe.Add(a, uint32(U)+8))
	y = aO
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	aP = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aP
	Fn8929(m, 0, 2, 9242581, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto S
p:
	Fn9640(m, o, k)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto g
q:
	V = 3
	goto r
}
func Fn3034(m *base.Module, l0 int32) {
	a := m.M
	var L, N, O, b, P, l, Q, R, S, n, T, U, V, o, W, X int32
	var Y, p, Z, aa, ab, q, ac, ad, ae, r, af, ag, ah, s, ai, aj int32
	var ak, t, al, am, an, u, ao, ap, aq, ar, v, c, w, x, g, y int32
	var as, at, au, av, z, d, A, B, h, C, aw, ax, ay, az, i, D int32
	var e, E, F, j, G, aA, aB, aC, aD, aE, aF, aG, H, f, I, J int32
	var k, K, aH, aI, aJ, aK, aL, aM, aN int32
	_, _, _, _, _, _, _, _, _, _ = R, U, X, aa, ad, ag, aj, am, ap, aF
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto e
	}
	if l0 != 0 {
		goto f
	}
g:
	aN = m.G0
	m.G0 = aN + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = *(*int32)(unsafe.Add(a, uint32(O)+20))
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch P - 1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	default:
	case 6:
		goto m
	}
b:
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn2969(m, aL, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto g
m:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	switch ar - 3 {
	case 0, 1:
		goto n
	default:
	case 4:
		goto o
	case 5, 6, 7, 8, 9, 10:
		goto p
	case 11:
		goto q
	}
c:
	goto b
l:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s != 0 {
		goto r
	}
s:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t != 0 {
		goto t
	}
u:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if u == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = Fn2989(m, ao, u)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
k:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = Fn2989(m, af, r)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
j:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = Fn2989(m, ac, q)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o != 0 {
		goto v
	}
w:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = Fn2989(m, Z, p)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto x
	}
y:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = Fn2989(m, T, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
x:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = Fn2989(m, Q, l)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		goto y
	}
a:
	return
v:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = Fn2989(m, W, o)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto w
r:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aj = Fn2989(m, ai, s)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto s
t:
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = Fn2989(m, al, t)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto u
q:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H == 0 {
		goto c
	}
	f = H
z:
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if J != 0 {
		goto A
	}
d:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	Fn2969(m, aJ, f)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if I != 0 {
		f = I
		goto z
	}
	goto c
p:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if D != 0 {
		goto B
	}
C:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = Fn2989(m, aE, i)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto c
o:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z == 0 {
		goto c
	}
	d = z
D:
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B != 0 {
		goto E
	}
F:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	Fn2969(m, ay, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if A != 0 {
		d = A
		goto D
	}
	goto c
n:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v == 0 {
		goto c
	}
	c = v
G:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x != 0 {
		goto H
	}
I:
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	Fn2969(m, au, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if w != 0 {
		c = w
		goto G
	}
	goto c
H:
	g = x
J:
	y = *(*int32)(unsafe.Add(a, uint32(g)+40))
	Fn3034(m, g)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if y != 0 {
		g = y
		goto J
	}
	goto I
E:
	h = B
K:
	C = *(*int32)(unsafe.Add(a, uint32(h)+40))
	Fn3034(m, h)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if C != 0 {
		h = C
		goto K
	}
	goto F
B:
	e = D
L:
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if F != 0 {
		goto M
	}
N:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	Fn2969(m, aC, e)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if E != 0 {
		e = E
		goto L
	}
	goto C
M:
	j = F
O:
	G = *(*int32)(unsafe.Add(a, uint32(j)+40))
	Fn3034(m, j)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if G != 0 {
		j = G
		goto O
	}
	goto N
A:
	k = J
P:
	K = *(*int32)(unsafe.Add(a, uint32(k)+40))
	Fn3034(m, k)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if K != 0 {
		k = K
		goto P
	}
	goto d
	goto d
}
func Fn3398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, t, u, h, v, w, x, i, y, z, c, A, B, C int32
	var D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T int32
	var g, U, j, V, W, k, X, l, n, Y, Z, o, aa, ab, d, ac int32
	var ad, ae, af, ag, p, ah, b, ai int32
	var e, f int64
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch s {
	case 0:
		goto d
	default:
	case 9, 10, 12, 13, 32:
		goto e
	case 34:
		goto f
	case 39:
		goto g
	case 62:
		goto h
	}
i:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, af, l1, 27)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2533
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+44))
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = ah | 4
	b = l1
b:
	ai = m.G0
	m.G0 = ai + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if Q != 1 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3119(m, R, S, 14)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	U = *(*int32)(unsafe.Add(a, uint32(g)+44))
	j = U | 4
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = j
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if V&16 != 0 {
		goto j
	}
	Fn3370(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	X = *(*int32)(unsafe.Add(a, uint32(k)+44))
	l = k
	n = X
k:
	if n&1 != 0 {
		goto l
	}
	o = l
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, l0, o, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto n
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ae
	b = l2
	goto b
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if J&16 == 0 {
		goto o
	}
p:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	O = Fn3357(m, L, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2539
	b = l1 + 1
	goto b
f:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if D&16 == 0 {
		goto r
	}
s:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	H = Fn3357(m, F, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2538
	b = l1 + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if t&16 == 0 {
		goto u
	}
v:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+44)))
	if v&1 != 0 {
		goto w
	}
	i = h
x:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c == 0 {
		goto y
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	C = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = C
	b = l1 + 1
	goto b
e:
	b = l1 + 1
	goto b
u:
	Fn3370(m, l0)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto v
	}
a:
	return 0
w:
	Fn3371(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = x
	goto x
y:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if B == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
r:
	Fn3370(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
o:
	Fn3370(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
j:
	l = g
	n = j
	goto k
l:
	Fn3371(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = Z
	goto m
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ad == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
}
func Fn3745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, C, j, h, b, f, c, D, q, r, O, E, P, Q, g, s int32
	var t, u, F, G, v, w, H, I, R, S, x, y, J, z, K, A int32
	var B, k, T, L, l, n, N, d, e, i, o int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = p + C
	if C == 0 {
		goto d
	}
	if uint32(l3) < 2 {
		goto d
	}
	h = p
	b = l2
g:
	f = h + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	D = base.I32_extend8_s(c)
	if 0 <= D {
		goto h
	}
	if uint32((D+95)&255) <= 62 {
		goto i
	}
	if f == j {
		goto j
	}
	r = h + 2
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	E = 1
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<(uint(E)%32))+uint32(_consts[27]))))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c<<(uint(E)%32))+uint32(_consts[28]))))
	g = P + Q
	if uint32(g-368) <= 641 {
		goto k
	}
l:
	if 11280 <= uint32(g) {
		goto e
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[29]))))
	if H == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	d = r
	e = b + 4
a:
	if uint32(j) <= uint32(d) {
		i = d
		o = e
		goto b
	}
	if uint32(e) < uint32(l2+l3<<2-4) {
		h = d
		b = e
		goto g
	}
	i = d
	o = e
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = j - i
	return (o - l2) >> 2
d:
	i = p
	o = l2
	goto b
h:
	q = b + 4
	if c != 126 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8254
	d = f
	e = q
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	d = f
	e = q
	goto a
m:
	if c != 92 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 165
	d = f
	e = q
	goto a
f:
	d = N
	e = b + 4
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 65216
	N = f
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	i = j
	o = b + 4
	goto b
e:
	x = 302
	y = 0
o:
	J = x + y
	z = int32(uint32(J) >> 1)
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J&-2)+uint32(_consts[30]))))
	if uint32(g) < uint32(K) {
		goto p
	}
	if uint32(g) <= uint32(K) {
		goto q
	}
	A = x
	B = z + 1
r:
	if B <= A {
		x = A
		y = B
		goto o
	}
	k = -1
	if uint32(c-253) < 3 {
		l = f
		n = k
		goto c
	}
	if c == 160 {
		l = f
		n = k
		goto c
	}
	if c == 128 {
		l = f
		n = k
		goto c
	}
	L = k
s:
	l = r
	n = L
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	N = l
	goto f
t:
	I = u << 1 & -4
	R = int32(*(*uint16)(unsafe.Add(a, uint32(I)+uint32(_consts[31]))))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	S = int32(*(*uint16)(unsafe.Add(a, uint32(I)+uint32(_consts[32]))))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	d = r
	e = b + 8
	goto a
k:
	s = 24
	t = 0
u:
	u = s + t
	F = int32(uint32(u) >> 1)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(u&-2)+uint32(_consts[33]))))
	if uint32(g) < uint32(G) {
		goto v
	}
	if uint32(g) <= uint32(G) {
		goto t
	}
	v = s
	w = F + 1
w:
	if w <= v {
		s = v
		t = w
		goto u
	}
	goto l
v:
	v = F - 1
	w = t
	goto w
q:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[34]))))
	L = T | 131072
	goto s
p:
	A = z - 1
	B = y
	goto r
}
func Fn3774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, w, x, y, z, A, B, q, ab, ac, C, D, E, F, r int32
	var c, d, e, b, f, k, ad, ae, s, o, p, G, H, I, J, K int32
	var L, t, af, ag, N, O, P, Q, R, S, T, U, u, ah, ai, V int32
	var W, v, X, Y, aj, g, h, Z, aa, l, n int32
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(i-j) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		l = j
		n = i
		goto b
	}
	E = j
	F = i
f:
	r = l0
	c = E
	d = F
	e = l1 + 1
g:
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(b) <= 1105 {
		goto h
	}
	if uint32(b+-8192) <= 1602 {
		f = b<<1 + 22658432
		goto a
	}
	if uint32(b-12032) <= 1237 {
		f = b<<1 + 22653968
		goto a
	}
	if uint32(b-19712) <= 21156 {
		f = b<<1 + 22641088
		goto a
	}
	if uint32(b-64000) <= 13 {
		f = b<<1 + 22594832
		goto a
	}
	if 485 < uint32(b-65024) {
		goto i
	}
	f = b<<1 + 22592816
a:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if k != 0 {
		goto j
	}
i:
	if b == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	Fn3937(m, b, 2765, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	s = e - 2
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(s) <= uint32(o-p) {
		g = p
		h = o
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = o - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(s) < uint32(J) {
		goto l
	}
	K = s
m:
	L = K + I
	t = Fn9507(m, G, H, L, 17)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	if t == 0 {
		l = p
		n = o
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	g = O + (p - ag) - N
	h = O + L
d:
	Z = 1
	aa = e - Z
	if aa != Z {
		r = r + 4
		c = g
		d = h
		e = aa
		goto g
	}
	l = g
	n = h
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	x = 1
	y = i - w - 16
	z = int32(uint32(y) >> (uint(x) % 32))
	if uint32(l1) < uint32(z) {
		goto n
	}
	A = l1
o:
	B = A + y
	q = Fn9507(m, w, x, B, 17)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	if q == 0 {
		l = j
		n = i
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	C = 16
	D = q + C
	E = D + (j - ac) - C
	F = B + D
	goto f
n:
	A = z
	goto o
c:
	return
j:
	if uint32(k) <= 128 {
		goto p
	}
	if uint32(d-c) < uint32(e) {
		goto q
	}
	v = c
	X = d
r:
	Y = 8
	aj = k<<(uint(Y)%32) | int32(uint32(k)>>(uint(Y)%32))
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(aj)
	g = v + 2
	h = X
	goto d
h:
	f = b<<1 + 22672592
	goto a
k:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ad)
	g = c + 1
	h = d
	goto d
l:
	K = J
	goto m
p:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(k)
	g = c + 1
	h = d
	goto d
q:
	P = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	Q = 1
	R = d - P - 16
	S = int32(uint32(R) >> (uint(Q) % 32))
	if uint32(e) < uint32(S) {
		goto s
	}
	T = e
t:
	U = T + R
	u = Fn9507(m, P, Q, U, 17)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	if u == 0 {
		l = c
		n = d
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = u
	V = 16
	W = u + V
	v = W + (c - ai) - V
	X = W + U
	goto r
s:
	T = S
	goto t
}
func Fn3802(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, p, q, i, f, r, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, F, G, H, j, g, I, J, K, L, N, O, P, b int32
	var k, l, c, n, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, o, ae, af, ag, ah, ai, aj, ak, al, am, an, d, e, ao int32
	h = 0
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < h {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if i&256 == 0 {
		goto h
	}
	g = i
i:
	if uint32(l0) <= 1105 {
		goto j
	}
	if uint32(l0+-8192) <= 1645 {
		goto k
	}
	if uint32(l0-12032) <= 1245 {
		goto l
	}
	if uint32(l0-19712) <= 21148 {
		goto m
	}
	if uint32(l0-43776) <= 11427 {
		goto n
	}
	if uint32(l0-63488) <= 523 {
		goto o
	}
	if 230 < uint32(l0-65280) {
		b = 0
		goto b
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[35]))))
	b = P
b:
	k = b & 65535
	if uint32(b&255) < 161 {
		goto p
	}
	l = k - 32896
q:
	if uint32(k) < 41216 {
		goto r
	}
	c = l
s:
	if c <= 0 {
		goto t
	}
	if 32896 < uint32(c) {
		goto e
	}
	if uint32(c-128) < 8353 {
		goto e
	}
	if 127 < uint32(c) {
		goto u
	}
	n = c
v:
	if g&16 != 0 {
		goto w
	}
x:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, n, V)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if 0 <= X {
		goto f
	}
	e = -1
d:
	ao = m.G0
	m.G0 = ao + 32
	return e
g:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = d
	goto d
h:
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
		d = f
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, 36, v)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x < 0 {
		d = f
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, 41, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B < 0 {
		d = f
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, 67, D)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F < 0 {
		d = f
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	j = H | 256
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = j
	g = j
	goto i
a:
	return 0
f:
	d = 0
	goto c
e:
	am = Fn3932(m, l0, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if 0 <= am {
		goto f
	}
	e = -1
	goto d
u:
	if g&16 == 0 {
		goto y
	}
z:
	o = -1
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, int32(uint32(c)>>8), ae)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag < 0 {
		d = o
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c&255, ai)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak < 0 {
		d = o
		goto c
	}
	goto f
j:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[36]))))
	b = I
	goto b
k:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[37]))))
	b = J
	goto b
l:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[38]))))
	b = K
	goto b
m:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[39]))))
	b = L
	goto b
n:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[40]))))
	b = N
	goto b
o:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[41]))))
	b = O
	goto b
p:
	l = l0
	goto q
r:
	c = l0
	goto s
t:
	if l0 == 0 {
		n = h
		goto v
	}
	goto e
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = m.T0[R].(func(*base.Module, int32, int32) int32)(m, 15, Q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if !(S < 0) {
		U = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		*(*int32)(unsafe.Add(a, uint32(l1)+28)) = U & -17
		goto x
	}
	e = -1
	goto d
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, 14, Z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if !(ab < 0) {
		ad = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		*(*int32)(unsafe.Add(a, uint32(l1)+28)) = ad | 16
		goto z
	}
	e = -1
	goto d
}
func Fn3855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, x, y, z, A, B, C, t, aa, ab, D, E, F, G, u int32
	var H, d, k, c, b, g, h, ac, ad, ae, af, I, ag, o, p, J int32
	var K, L, N, O, P, v, ah, ai, Q, R, q, aj, ak, r, s, S int32
	var T, U, V, W, X, w, al, am, Y, Z, e, f, l, n int32
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(i-j) < uint32(l1) {
		goto f
	}
	if l1 == 0 {
		l = j
		n = i
		goto c
	}
	F = j
	G = i
g:
	u = l0
	H = l1
	d = F
	k = G
h:
	c = H - 1
	b = *(*int32)(unsafe.Add(a, uint32(u)))
	if 256 <= uint32(b) {
		goto i
	}
	if b == 157 {
		goto d
	}
	if b == 144 {
		goto d
	}
	if b&253 == 141 {
		goto d
	}
	if b == 129 {
		goto d
	}
	if 4294967263 < uint32(b-160) {
		goto j
	}
d:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(b)
	e = d + 1
	f = k
a:
	if c != 0 {
		u = u + 4
		H = c
		d = e
		k = f
		goto h
	}
	l = e
	n = f
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	y = 1
	z = i - x - 16
	A = int32(uint32(z) >> (uint(y) % 32))
	if uint32(l1) < uint32(A) {
		goto k
	}
	B = l1
l:
	C = B + z
	t = Fn9507(m, x, y, C, 17)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if t == 0 {
		l = j
		n = i
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	D = 16
	E = t + D
	F = E + (j - ab) - D
	G = E + C
	goto g
k:
	B = A
	goto l
b:
	return
i:
	g = 22729168
	h = 3
m:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if b == ac {
		goto n
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(g+2))))
	if b == ad {
		goto o
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(g+4))))
	if b == ae {
		goto p
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(g+6))))
	if b == af {
		q = h
		goto e
	}
	I = h + 4
	if I != 35 {
		g = g + 8
		h = I
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	Fn3937(m, b, 2865, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(c) <= uint32(o-p) {
		e = p
		f = o
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	K = 1
	L = o - J - 16
	N = int32(uint32(L) >> (uint(K) % 32))
	if uint32(c) < uint32(N) {
		goto q
	}
	O = c
r:
	P = O + L
	v = Fn9507(m, J, K, P, 17)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if v == 0 {
		l = p
		n = o
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = v
	Q = 16
	R = v + Q
	e = R + (p - ai) - Q
	f = R + P
	goto a
e:
	aj = q | 128
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aj)
	e = d + 1
	f = k
	goto a
p:
	q = h - 1
	goto e
o:
	q = h - 2
	goto e
n:
	q = h - 3
	goto e
q:
	O = N
	goto r
j:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	Fn3937(m, b, 2865, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(c) <= uint32(r-s) {
		e = s
		f = r
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	T = 1
	U = r - S - 16
	V = int32(uint32(U) >> (uint(T) % 32))
	if uint32(c) < uint32(V) {
		goto s
	}
	W = c
t:
	X = W + U
	w = Fn9507(m, S, T, X, 17)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if w == 0 {
		l = s
		n = r
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = w
	Y = 16
	Z = w + Y
	e = Z + (s - am) - Y
	f = Z + X
	goto a
s:
	W = V
	goto t
}
func Fn4056(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, y, z, A, h, B, C, D, e, f, E, F, G, H, I int32
	var J, K, b, i, L, N, O, j, P, Q, R, S, T, U, k, V int32
	var W, X, Y, Z, l, aa, ab, ac, ad, ae, n, af, ag, ah, ai, aj int32
	var o, ak, al, am, an, ao, ap, p, aq, ar, as, at, au, q, av, r int32
	var aw, ax, s, ay, az, aA, t, aB, aC, aD, aE, aF, u, aG, aH, aI int32
	var aJ, aK, v, aL, aM, aN, aO, aP, w, aQ, aR, aS, aT, aU, g, aV int32
	var aW, x, aX int32
	d = m.G0
	c = d + -64
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	A = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d + -4
	if z == 8 {
		goto f
	}
	h = 0
g:
	B = Fn9566(m, y, h, 9069318, d+-16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+60))
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(H) <= 1 {
		goto i
	}
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(j)+856))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+20))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 1 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(p)+856))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+132))
	as = m.T0[ar].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch au {
	case 0:
		q = 28
		goto c
	case 1:
		goto m
	default:
	}
n:
	az = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if az&1 == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(t)+856))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+68))
	aD = m.T0[aC].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(u)+856))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+76))
	aI = m.T0[aH].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(v)+856))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+68))
	aN = m.T0[aM].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+856))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	aS = m.T0[aR].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn4099(m, aI, aN, aS)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c - -64
	return
f:
	h = l0 + 16
	goto g
a:
	return
h:
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	Fn11878(m, 0, 8916315, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
i:
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	Fn11878(m, 0, 8895217, d+-48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
j:
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = N
	Fn11878(m, 0, 8895217, d+-32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
k:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if T&1 == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(k)+856))
	W = *(*int32)(unsafe.Add(a, uint32(V)+68))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+856))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+76))
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(n)+856))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+68))
	ah = m.T0[ag].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+856))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	am = m.T0[al].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn4099(m, ac, ah, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
o:
	g = Fn9498(m, 1, 12)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	aW = *(*int32)(unsafe.Add(a, _consts[44]))
	x = Fn4122(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	*(*int32)(unsafe.Add(a, uint32(x-8))) = g
	goto b
c:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+856))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+q)))
	s = m.T0[ax].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if s != 0 {
		goto o
	}
	goto n
m:
	q = 24
	goto c
}
func Fn4227(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, ad, b, e, f, g, D, ae, af, q, h, E, i, r, F, G int32
	var ag, ah, H, I, ai, aj, J, s, j, t, u, K, L, ak, al, N int32
	var O, P, am, v, Q, k, an, w, R, ao, ap, x, y, l, S, n int32
	var o, z, T, U, aq, ar, V, W, as, at, X, A, p, B, C, Y int32
	var Z, au, av, aa, ab, ac, aw, c int32
	d = 0
	ad = m.G0
	b = ad - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[45]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = (l0 + 7) & -8
	if uint32(g) <= uint32(f) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	Fn4144(m, 2, 9239549, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[45]))
	h = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if h <= 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if h != 1 {
		goto g
	}
	u = d
	K = d
h:
	L = *(*int32)(unsafe.Add(a, uint32(E+K<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(L)+4))
	al = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = ak - al
	if uint32(u) < uint32(N) {
		goto i
	}
	O = u
j:
	P = O
k:
	if uint32(P) <= 65535 {
		goto c
	}
	c = 0
a:
	m.G0 = b + 32
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	Fn4144(m, 2, 9239549, b+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[45]))
	l = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if l <= x {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	n = 0
	if l != 1 {
		goto l
	}
	C = n
	Y = n
m:
	Z = *(*int32)(unsafe.Add(a, uint32(S+Y<<2)))
	au = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	av = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	aa = au - av
	if uint32(C) < uint32(aa) {
		goto n
	}
	ab = C
o:
	ac = ab
p:
	if uint32(ac) <= 65535 {
		goto e
	}
	c = x
	goto a
q:
	v = ae
	Q = D
r:
	k = *(*int32)(unsafe.Add(a, uint32(v)))
	an = *(*int32)(unsafe.Add(a, uint32(k)+4))
	w = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(an-w) < uint32(g) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = g + w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f - g
	ao = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c = ao + w
	goto a
f:
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D <= 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	goto q
b:
	return 0
c:
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(am)
	c = 0
	goto a
g:
	i = E
	r = d
	F = d
t:
	G = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = ag - ah
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	ai = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = ai - aj
	if uint32(r) < uint32(J) {
		goto u
	}
	s = r
v:
	if uint32(s) < uint32(H) {
		goto w
	}
	j = s
x:
	t = F + 2
	if h&2147483646 != t {
		i = i + 8
		r = j
		F = t
		goto t
	}
	if h&1 == 0 {
		P = j
		goto k
	}
	u = j
	K = t
	goto h
u:
	s = J
	goto v
w:
	j = H
	goto x
i:
	O = N
	goto j
s:
	R = Q - 1
	if R != 0 {
		v = v + 4
		Q = R
		goto r
	}
	goto d
e:
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(aw)
	c = x
	goto a
l:
	o = S
	z = n
	T = n
y:
	U = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(U)+8))
	V = aq - ar
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	as = *(*int32)(unsafe.Add(a, uint32(W)+4))
	at = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = as - at
	if uint32(z) < uint32(X) {
		goto z
	}
	A = z
A:
	if uint32(A) < uint32(V) {
		goto B
	}
	p = A
C:
	B = T + 2
	if l&2147483646 != B {
		o = o + 8
		z = p
		T = B
		goto y
	}
	if l&1 == 0 {
		ac = p
		goto p
	}
	C = p
	Y = B
	goto m
z:
	A = X
	goto A
B:
	p = V
	goto C
n:
	ab = aa
	goto o
}
func Fn4395(m *base.Module, l0 int32) {
	a := m.M
	var F, G, b, n, H, I, J, o, K, L, N, p, O, P, Q, q int32
	var r, R, S, c, s, T, t, U, d, u, V, v, W, k, w, l int32
	var x, j, g, X, Y, y, Z, aa, h, z, ab, A, ac, ad, e, ae int32
	var B, af, ag, ah, i, ai, aj, C, ak, f, al, D, am, an, ao, ap int32
	var aq int32
	var E int64
	_ = R
	F = m.G0
	m.G0 = F - 32
	G = m.G0
	if G < 0 {
		goto h
	}
	b = l0 - 88
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n != 0 {
		goto i
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if o != 0 {
		goto k
	}
l:
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p != 0 {
		goto m
	}
n:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		goto g
	}
	R = m.T0[r].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s&64 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	t = T - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto c
	}
	if s&128 != 0 {
		goto o
	}
	Fn9443(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if d == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u&64 != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	v = V - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto d
	}
	if u&128 != 0 {
		goto p
	}
	Fn9443(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if k != 0 {
		goto q
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)+36))
	switch ad&15 - 8 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	f = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if f != 0 {
		goto u
	}
v:
	Fn11604(m, b+88)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = m.G0
	m.G0 = aq + 32
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn11320(m, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9487(m, I)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		goto j
	}
a:
	return
k:
	Fn11320(m, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9487(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto l
m:
	Fn11320(m, p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9487(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto n
o:
	Fn28045(m, c)
	a = m.M
	goto c
p:
	Fn28045(m, d)
	a = m.M
	goto d
q:
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 0 < w {
		goto w
	}
	A = k
x:
	Fn9443(m, A)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto r
w:
	l = k
	x = 0
	j = w
y:
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	if g == 0 {
		h = j
		goto e
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if X&64 != 0 {
		h = j
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	y = Y - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		h = j
		goto e
	}
	Fn9443(m, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	h = aa
e:
	z = x + 1
	if z < h {
		l = l + 12
		x = z
		j = h
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = ab
	goto x
s:
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if i == 0 {
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ai&64 != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	C = aj - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		goto b
	}
	Fn11322(m, i)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
t:
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if e == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	B = ae - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B == 0 {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ag&-1008 != 0 {
		goto b
	}
	Fn11215(m, e)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
z:
	Fn11600(m, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
u:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	D = al - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D == 0 {
		goto A
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if an&-1008 != 0 {
		goto f
	}
	Fn11215(m, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto v
A:
	Fn11600(m, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4624(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, y, z, e, f, A, B, C, D, E, F, G, g int32
	var H, h, I, J, K, L, N, i, O, P, Q, j, R, k, S, T int32
	var U, V, l, n, W, X, Y, Z, aa, o, p, ab, q, ac, ad, ae int32
	var af, r, ag, s, t, ah, u, ai, aj, ak, c, d, al, am, an, ao int32
	v = m.G0
	b = v - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 96
	y = Fn9561(m, w, 9042823, b+80)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	K = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 100
	L = Fn9561(m, J, 8719932, b - -64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 96
	U = Fn9561(m, T, 9053415, b+48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 100
	ae = Fn9561(m, ad, 8720096, b+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	Fn11881(m, 8682842, b+16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	m.G0 = b + 112
	return
c:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	am = Fn27210(m, al, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == -1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
a:
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = e + 16
	A = Fn28006(m, f, b+108, 10)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if C != f+D {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	g = G - 16
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if H != 0 {
		c = A
		d = g
		goto c
	}
	h = 0
	Fn11878(m, h, 8916859, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
i:
	Fn11882(m, 8915465, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if i <= 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	j = Q - 16
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if R != 0 {
		c = i
		d = j
		goto c
	}
	k = 0
	Fn11878(m, k, 8916859, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
j:
	Fn11882(m, 8915465, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	n = l + 16
	W = Fn28006(m, n, b+108, 10)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if Y != n+Z {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, _consts[47]))
	p = 0
	Fn8929(m, p, 8192, 8911708, p)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if o != 0 {
		goto l
	}
	q = 0
	Fn11878(m, q, 8479709, q)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
k:
	Fn11882(m, 8915465, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
l:
	c = W
	d = o - 16
	goto c
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r <= 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, _consts[47]))
	t = 0
	Fn8929(m, t, 8192, 8911708, t)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if s != 0 {
		goto n
	}
	u = 0
	Fn11878(m, u, 8479709, u)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
m:
	Fn11882(m, 8915465, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
n:
	c = r
	d = s - 16
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn8929(m, 0, 2, 8431481, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4871(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, e, i, f, g, j, H, I, J, K, L, N, x, c, O, k int32
	var P, Q, y, R, q, S, T, U, z, V, W, r, s, X, A, t int32
	var B, l, n, Y, C, Z, aa, D, u, E, v, o, ab, ac, ad, ae int32
	var w, F, af, ag, ah, ai, aj, ak, al, am, an, ao, b, p, ap, aq int32
	var ar, as, h int32
	var at, au, av, aw, ax, d int64
	_, _, _ = S, V, al
	G = m.G0
	e = G - 48
	m.G0 = e
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+48))
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(j) < 15 {
		goto e
	}
	at = *(*int64)(unsafe.Add(a, uint32(g)+16))
	au = *(*int64)(unsafe.Add(a, uint32(g+23)))
	if at^7867277767369846830|(au^7022344802737087853) != 0 {
		goto e
	}
	if j == 19 {
		goto i
	}
	if uint32(j) < 31 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+88))
	L = Fn11258(m, K+36, g+32, j-30)
	a = m.M
	if L != 0 {
		goto c
	}
	h = 1
b:
	m.G0 = e + 48
	return h
e:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+106)))
	if N&2 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	x = 0
	c = Fn11854(m, x, 8675748, e+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = f + 24
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if P != 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+16))
	y = base.B2i32(Q != 0)
l:
	R = *(*int32)(unsafe.Add(a, uint32(f)+88))
	q = R + 36
	if y == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z == 0 {
		goto n
	}
	r = z
o:
	s = *(*int32)(unsafe.Add(a, uint32(q)+16))
	X = *(*int32)(unsafe.Add(a, uint32(q)+12))
	A = *(*int32)(unsafe.Add(a, uint32(s+(X|r)<<2)))
	if A == -1 {
		goto p
	}
	t = A + s
	B = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if B == c {
		v = t
		goto f
	}
	l = t
	n = B
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if Y != r {
		goto d
	}
	if n == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != Z {
		goto d
	}
	aa = Fn28009(m, n+16, c+16, C)
	a = m.M
	if aa == 0 {
		v = l
		goto f
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if D == -1 {
		goto r
	}
	u = D + s
	E = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if E != c {
		l = u
		n = E
		goto q
	}
	v = u
f:
	o = v
g:
	if o != 0 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	F = Fn11291(m, w+36, c, e+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if F != 0 {
		goto t
	}
	Fn9443(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(e))) = ak + 16
	al = Fn11852(m, i, 0, 9281423, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = 2
	goto b
c:
	h = 0
	goto b
i:
	av = *(*int64)(unsafe.Add(a, uint32(g)+16))
	aw = *(*int64)(unsafe.Add(a, uint32(g+24)))
	ax = *(*int64)(unsafe.Add(a, uint32(g+27)))
	if av^7867277767369846830|(aw^3342080360130376805)|(ax^7955998168069726564) != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+88))
	I = Fn4870(m, H+200, f, i)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		h = I
		goto b
	}
a:
	return 0
j:
	h = 0
	goto b
k:
	y = 1
	goto l
m:
	S = Fn11316(m, q, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = x
	goto b
n:
	V = Fn11774(m, c)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = W
	goto o
p:
	o = 0
	goto g
r:
	o = 0
	goto g
s:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = Fn4870(m, k, ab, i)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	h = ac
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(F))) = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = d
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+97)) = d
	ap = 48
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+105)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	aq = 64
	*(*uint16)(unsafe.Add(a, uint32(b)+106)) = uint16(aq)
	ar = Fn4870(m, k, b, i)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	h = ar
	goto b
u:
	an = Fn9472(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	b = an
	goto h
t:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(w)+40)))
	if ag&128 == 0 {
		goto u
	}
	ah = Fn9441(m, 112)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	b = ah
	goto h
}
func Fn5579(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, c, t, l, b, N, O, n, u, v, w, j, o, e, P, Q int32
	var R, S, T, k, U, x, p, y, V, z, W, A, X, Y, Z, aa int32
	var ab, ac, d, B, ad, C, ae, q, r, af, D, f, E, g, ag, F int32
	var G, ah, ai, aj, h, H, ak, I, al, J, am, K, an, s, ao, ap int32
	var aq, i int32
	L = m.G0
	c = L - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	if t != 0 {
		goto h
	}
	ap = Fn6310(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	i = ap
b:
	m.G0 = c + 16
	return i
h:
	l = 2
i:
	b = Fn6310(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	v = base.I32_rem_u_s(O, u)
	w = n
	j = 0
	o = u
j:
	e = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(v) < uint32(j) {
		k = o
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(P+j) <= uint32(v) {
		k = o
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	R = Fn5550(m, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	k = T
f:
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = U + j
	if uint32(x) < uint32(k) {
		w = e
		j = x
		o = k
		goto j
	}
l:
	y = 0
	Fn8929(m, y, 8, 8839801, y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z&64 != 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	A = W - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto g
	}
	if z&128 != 0 {
		goto m
	}
	Fn9443(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
g:
	aa = Fn6310(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	i = aa
	goto b
n:
	s = 0
	Fn8929(m, s, 2, 8893696, s)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		i = s
		goto b
	}
a:
	return 0
o:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if d == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B&64 != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	C = ad - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto c
	}
	if B&128 != 0 {
		goto p
	}
	Fn9443(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(p)+108))
	if r == 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)+12))
	D = r + 16
	f = af
r:
	E = q + f
	g = Fn9490(m, E&-8+24)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	F = g + 16
	if f != 0 {
		goto s
	}
t:
	if q != 0 {
		goto u
	}
v:
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = g
	ah = Fn5576(m, p, G+12)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		i = b
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if H&64 != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	I = ak - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto d
	}
	if H&128 != 0 {
		goto w
	}
	Fn9443(m, h)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if J&64 != 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	K = am - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		goto e
	}
	if J&128 != 0 {
		goto x
	}
	Fn9443(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	if l != 0 {
		l = l - 1
		goto i
	}
	goto n
k:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if p != 0 {
		goto o
	}
	goto l
m:
	Fn28045(m, b)
	a = m.M
	X = Fn6310(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	i = X
	goto b
p:
	Fn28045(m, d)
	a = m.M
	goto c
q:
	D = 22814576
	f = 17
	goto r
s:
	base.MemoryCopy(m, F, D, f)
	goto t
u:
	base.MemoryCopy(m, f+F, b+16, q)
	goto v
w:
	Fn28045(m, h)
	a = m.M
	goto d
x:
	Fn28045(m, b)
	a = m.M
	goto e
}
func Fn6071(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, B, C, D, e, q, E, F, r, G, j, H, I, J, K int32
	var L, N, O, P, d, k, Q, f, l, R, g, S, n, T, s, U int32
	var t, V, W, h, o, i, X, Y, c, Z, aa, ab, ac, u, v, ad int32
	var ae, w, af, ag, ah, p, ai, x, aj, y, ak, al, am, z, an, ao int32
	var ap int64
	_ = an
	A = m.G0
	b = A - 16
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(D-16)))
	if e == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if H == 1 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(j)+68))
	d = P
k:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d+24))))
	if base.B2i32(2 <= uint32(k-63))&base.B2i32(k != 164) == 0 {
		goto l
	}
m:
	d = d + 28
	goto k
a:
	m.G0 = b + 16
	return
h:
	Fn9528(m)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto a
	}
b:
	return
i:
	q = *(*int32)(unsafe.Add(a, _consts[48]))
	if q != 0 {
		goto n
	}
o:
	r = 0
	Fn11878(m, r, 8491231, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
n:
	E = *(*int32)(unsafe.Add(a, uint32(q)+16))
	F = *(*int32)(unsafe.Add(a, _consts[49]))
	if E == F {
		goto a
	}
	goto o
c:
	am = *(*int32)(unsafe.Add(a, _consts[49]))
	z = 0
	an = Fn10008(m, am, z, 8781752, z)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto a
d:
	if n&255 != 11 {
		goto p
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	if o != 2 {
		goto q
	}
	c = Fn9465(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	ap = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(ab)
e:
	p = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ai == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	y = aj - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto a
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j)+7)))
	if I&4 != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = Fn9666(m, b, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == -1 {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	n = N
	goto d
r:
	if k != 64 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if f == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if g&65280 == 0 {
		n = g
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = S + 1
	n = g
	goto d
l:
	Q = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if Q == O+1 {
		goto r
	}
	goto m
p:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if T == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	t = U - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
s:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+16))
	u = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	v = 16
	ad = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+20))
	w = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	af = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ag = Fn11788(m, u+v, ad, 9159636, 2, w+v, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag
	goto e
q:
	if o == 517 {
		goto s
	}
	if o != 65 {
		p = 1
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if X&64 != 0 {
		p = 6
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	goto e
}
func Fn6390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, aj, b, A, B, ak, r, C, al, s, D, am, t, c, E, F int32
	var G, H, I, an, ao, ap, aq, ar, n, as, at, au, av, aw, ax, J int32
	var g, d, ay, K, az, u, o, L, N, O, P, Q, R, v, h, w int32
	var i, S, x, T, U, p, q, V, W, aA, aB, aC, X, aD, j, aE int32
	var Y, aF, y, Z, aG, aH, aI, aJ, aK, aL, k, f, aM, aa, aN, ab int32
	var aO, ac, aP, ad, aQ, ae, af, e, ag, ah, aR, aS, aT, aU, z int32
	var ai, aV, aW, aX, aY int64
	_, _, _, _, _ = am, aw, aE, aH, aU
	l = 0
	aj = m.G0
	b = aj - 4272
	m.G0 = b
	base.MemoryFill(m, b+4128, l, int32(144))
	A = 16
	B = l0 + A
	ak = m.G0
	r = ak - A
	m.G0 = r
	C = Fn27799(m, B, r+12, 25711556, 25711560, 1)
	a = m.M
	if C == -1 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, _consts[52]))
	s = Fn27792(m, C, al, 67117060)
	a = m.M
	if s == -1 {
		t = l
		goto e
	}
	D = Fn12049(m, s)
	a = m.M
	if D != 0 {
		t = D
		goto e
	}
	am = Fn12030(m, s)
	a = m.M
	t = 0
e:
	c = t
i:
	m.G0 = r + 16
	if c == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 4096 <= uint32(n) {
		goto k
	}
	if n != 0 {
		goto l
	}
m:
	ax = 47
	*(*uint8)(unsafe.Add(a, uint32(b+32+n))) = uint8(ax)
	J = Fn27765(m, c)
	a = m.M
	if J != 0 {
		goto n
	}
	ah = l
o:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn28045(m, aS)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Fn28045(m, aT)
	a = m.M
	Fn28045(m, c)
	a = m.M
	aU = Fn12030(m, aR)
	a = m.M
	z = ah
f:
	m.G0 = b + 4272
	return z
h:
	*(*int32)(unsafe.Add(a, _consts[53])) = 44
	c = 0
	goto i
j:
	E = *(*int32)(unsafe.Add(a, _consts[53]))
	F = *(*int32)(unsafe.Add(a, _consts[54]))
	if F == 0 {
		goto p
	}
	H = F
q:
	if uint32(E) <= 76 {
		goto r
	}
	I = 0
s:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[55]))))
	ao = *(*int32)(unsafe.Add(a, uint32(H)+20))
	ap = Fn27883(m, an+24459168, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn8929(m, 0, 8, 9243093, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	z = -1
	goto f
p:
	G = 25711880
	*(*int32)(unsafe.Add(a, _consts[54])) = G
	H = G
	goto q
r:
	I = E
	goto s
b:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	Fn8929(m, 0, 8, 8751252, b+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn28045(m, au)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Fn28045(m, av)
	a = m.M
	Fn28045(m, c)
	a = m.M
	aw = Fn12030(m, at)
	a = m.M
	z = -1
	goto f
l:
	base.MemoryCopy(m, b+32, B, n)
	goto m
n:
	g = J
	d = l
t:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if ay != 46 {
		goto g
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if K == 0 {
		e = d
		goto a
	}
	if K != 46 {
		goto g
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g)+11)))
	if az == 0 {
		e = d
		goto a
	}
g:
	u = g + 9
	o = Fn28022(m, u)
	a = m.M
	L = o + 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 4095 < uint32(L+N) {
		e = d
		goto a
	}
	O = b + N + 33
	if o != 0 {
		goto u
	}
v:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(o+O))) = uint8(P)
	if l2 == P {
		goto w
	}
	aI = Fn12073(m, b+32, b+4128)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI != 0 {
		e = d
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	if aK&61440 != 16384 {
		e = d
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = L + aL
	f = Fn9490(m, k&-8+24)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	aa = f + 16
	if k != 0 {
		goto x
	}
y:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(k+aa))) = uint8(aN)
	ab = Fn6390(m, f, l1, l2-1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ac&64 != 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = aP - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto c
	}
	if ac&128 != 0 {
		goto z
	}
	Fn9443(m, f)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
c:
	ae = 0
	if ae < ab {
		goto A
	}
	af = ae
B:
	e = af + d
a:
	ag = Fn27765(m, c)
	a = m.M
	if ag != 0 {
		g = ag
		d = e
		goto t
	}
	ah = e
	goto o
u:
	base.MemoryCopy(m, O, u, o)
	goto v
w:
	Q = 9006334
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if R == 0 {
		goto C
	}
	v = g + 10
	h = Q
	w = 4
	i = R
D:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if i != S {
		p = h
		q = i
		goto d
	}
	if S == 0 {
		p = h
		q = i
		goto d
	}
	if w == 0 {
		p = h
		q = i
		goto d
	}
	x = 1
	T = h + x
	U = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if U != 0 {
		v = v + x
		h = T
		w = w - x
		i = U
		goto D
	}
	p = T
	q = 0
d:
	V = p
	W = q
E:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if W-aA != 0 {
		e = d
		goto a
	}
	aB = Fn12073(m, b+32, b+4128)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if aB != 0 {
		e = d
		goto a
	}
	X = b + 24
	aD = m.G0
	j = aD - 16
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	ai = 1000000000
	aE = Fn27780(m, 0, ai, j+8)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(j)+8))
	aW = base.I64_div_u_s(aV, ai)
	if X != 0 {
		goto F
	}
G:
	m.G0 = j + 16
	aX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	if aX-aY <= base.I64_extend_i32_s(l1) {
		e = d
		goto a
	}
	Y = 1
	aF = m.G0
	y = aF - 16
	m.G0 = y
	Z = Fn27799(m, b+32, y+12, 25711556, 25711560, Y)
	a = m.M
	if Z == -1 {
		goto H
	}
	aG = *(*int32)(unsafe.Add(a, _consts[52]))
	aH = Fn27795(m, Z, aG)
	a = m.M
I:
	m.G0 = y + 16
	e = d + Y
	goto a
C:
	V = Q
	W = 0
	goto E
F:
	*(*int64)(unsafe.Add(a, uint32(X))) = aW
	goto G
H:
	*(*int32)(unsafe.Add(a, _consts[53])) = 44
	goto I
x:
	base.MemoryCopy(m, aa, b+32, k)
	goto y
z:
	Fn28045(m, f)
	a = m.M
	goto c
A:
	af = ab
	goto B
}
func Fn6448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, p, L, i, N, ai, q, r, aj, O, s, ak, al, t, c int32
	var am, j, an, u, ao, P, v, k, w, x, Q, ap, R, d, y, z int32
	var A, S, aq, T, e, U, ar, B, V, C, f, as, l, at, D, au int32
	var W, E, n, F, G, X, av, Y, g, H, I, J, Z, aw, aa, h int32
	var ab, ax, ac, ad, ay, az, ae, aA, af, aB, aC, aD, K, ag, aE, aF int32
	var aG, aH, aI, o int32
	ah = m.G0
	b = ah - 48
	m.G0 = b
	if l3 != 0 {
		goto n
	}
o:
	p = l0 - 72
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if L != 0 {
		goto p
	}
q:
	N = 0
	Fn11878(m, N, 8895068, N)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	o = 25638072
h:
	m.G0 = b + 48
	return o
n:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	goto o
r:
	q = l0 - 44
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	switch r {
	case 0:
		goto s
	case 1, 2:
		goto j
	case 3:
		V = i
		goto t
	default:
		O = i
	}
u:
	s = Fn6406(m, p, O, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r == 1 {
		goto v
	}
	B = s
w:
	if B == 0 {
		goto b
	}
	V = B
t:
	C = l1 + 16
	f = V
x:
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if as != 1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+36))
	at = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	D = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	if D == 0 {
		goto y
	}
	if l == 0 {
		goto c
	}
z:
	if at != 0 {
		goto A
	}
	W = 8
B:
	E = *(*int32)(unsafe.Add(a, uint32(l+W)))
	if D != 0 {
		goto C
	}
	n = 0
D:
	if E == n {
		goto E
	}
	if E == 0 {
		goto F
	}
	if n == 0 {
		goto G
	}
	F = E
	G = n
H:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if X != av {
		goto I
	}
	Y = 1
	if X != 0 {
		F = F + Y
		G = G + Y
		goto H
	}
	g = 1
d:
	if g == 0 {
		goto c
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if H == C {
		goto J
	}
	if H == 0 {
		goto K
	}
	if C == 0 {
		goto L
	}
	I = H
	J = C
M:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if Z != aw {
		goto N
	}
	aa = 1
	if Z != 0 {
		I = I + aa
		J = J + aa
		goto M
	}
	h = 1
e:
	if h == 0 {
		goto c
	}
	o = 0
	goto h
p:
	i = *(*int32)(unsafe.Add(a, uint32(L)))
	if i != 0 {
		goto r
	}
	goto q
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ax&64 != 0 {
		goto O
	}
	ac = 262
P:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = 0
	ay = Fn6461(m, l0, b+8, ad, ad, b+44)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	ae = 25638072
	if ay == ae {
		o = ae
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	af = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	aC = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	Fn6411(m, p, aA, b+24, af, af, aB, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	K = l0 - 24
	ag = l0 - 16
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if aE != 0 {
		goto Q
	}
l:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(K))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0-20))) = aI
	o = K
	goto h
j:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	O = aj
	goto u
s:
	*(*int32)(unsafe.Add(a, uint32(q))) = 2
	goto j
v:
	if s == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0-56)))
	t = al + 16
	c = s
R:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if am != 1 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	an = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	u = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	if u == 0 {
		goto S
	}
	if j == 0 {
		goto i
	}
T:
	if an != 0 {
		goto U
	}
	P = 8
V:
	v = *(*int32)(unsafe.Add(a, uint32(j+P)))
	if u != 0 {
		goto W
	}
	k = 0
X:
	if v == k {
		goto Y
	}
	if v == 0 {
		goto Z
	}
	if k == 0 {
		goto aa
	}
	w = v
	x = k
ab:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if Q != ap {
		goto ac
	}
	R = 1
	if Q != 0 {
		w = w + R
		x = x + R
		goto ab
	}
	d = 1
f:
	if d == 0 {
		goto i
	}
m:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == t {
		goto ad
	}
	if y == 0 {
		goto ae
	}
	if t == 0 {
		goto af
	}
	z = y
	A = t
ag:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if S != aq {
		goto ah
	}
	T = 1
	if S != 0 {
		z = z + T
		A = A + T
		goto ag
	}
	e = 1
g:
	if e != 0 {
		goto ai
	}
i:
	U = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if U != 0 {
		c = U
		goto R
	}
	goto b
ai:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = ar
	goto w
S:
	if j == 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ao != 0 {
		goto T
	}
	goto m
U:
	P = 12
	goto V
W:
	k = u + 16
	goto X
Y:
	d = 1
	goto f
Z:
	d = 0
	goto f
aa:
	d = 0
	goto f
ac:
	d = 0
	goto f
ad:
	e = 1
	goto g
ae:
	e = 0
	goto g
af:
	e = 0
	goto g
ah:
	e = 0
	goto g
c:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ab != 0 {
		f = ab
		goto x
	}
	goto b
y:
	if l == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if au != 0 {
		goto z
	}
	goto k
A:
	W = 12
	goto B
C:
	n = D + 16
	goto D
E:
	g = 1
	goto d
F:
	g = 0
	goto d
G:
	g = 0
	goto d
I:
	g = 0
	goto d
J:
	h = 1
	goto e
K:
	h = 0
	goto e
L:
	h = 0
	goto e
N:
	h = 0
	goto e
O:
	ac = 6
	goto P
Q:
	Fn11805(m, K)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn7274(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, Y, b, B, Z, q, r, aa, s, ab, ac, C, ad, ae, D, E int32
	var F, G, H, af, g, t, ag, ah, f, I, J, ai, h, aj, K, ak int32
	var al, am, u, L, an, v, c, i, N, j, O, ao, ap, aq, k, P int32
	var Q, R, ar, as, at, au, av, aw, ax, ay, S, az, aA, aB, aC, aD int32
	var aE, aF, d, aG, e, w, aH, x, aI, T, aJ, y, z, U, aK, V int32
	var W, X, l, n, o, p, aL int32
	_ = ax
	A = 0
	Y = m.G0
	b = Y - 32
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B&-2 != 2 {
		goto i
	}
	q = l0 + 48
	r = 9
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aa != 7 {
		goto j
	}
	s = l0 - -64
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ab == 4 {
		goto k
	}
	C = 2
	ad = Fn9553(m, s, b+28, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto e
	}
	l = s
	n = 0
	o = C
	p = r
c:
	Fn9530(m, p, o, 0, n, l)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
i:
	Fn9529(m, 2, 3)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		l = A
		n = 0
		o = A
		p = 1
		goto c
	}
a:
	return
j:
	l = q
	n = 6
	o = 1
	p = r
	goto c
e:
	if B == 2 {
		g = 0
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if D == 3 {
		g = 1
		goto d
	}
	E = 2
	if D != E {
		goto l
	}
	g = 0
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if t <= 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	f = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	if f < t {
		goto n
	}
	I = t
o:
	J = 1
	ai = base.I32_div_s(f-J, I)
	h = Fn11265(m, ai+J)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if h == 0 {
		goto p
	}
	K = 1
	ak = Fn11269(m, h, K, K)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == -1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if L == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)+16))
	v = 0
	c = an
	i = v
	N = v
	j = v
	O = L
r:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if ao&4 != 0 {
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = ap
	P = j
	Q = aq
	R = c + 24
t:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ar != 0 {
		goto u
	}
	W = i
v:
	X = O - 1
	if X != 0 {
		c = R
		i = W
		N = k
		j = P
		O = X
		goto r
	}
	goto b
k:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	goto e
l:
	F = 3
	G = l0 + 80
	H = Fn9550(m, G, F)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if H == 2 {
		l = G
		n = E
		o = F
		p = r
		goto c
	}
	g = base.B2i32(H != 0)
	goto d
m:
	Fn9538(m, 2, 9213396, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
n:
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
		I = f
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
q:
	Fn9443(m, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
s:
	k = N
	P = j + 1
	Q = j
	R = c + 16
	goto t
u:
	if i == 0 {
		goto w
	}
x:
	if g != 0 {
		goto y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aE = Fn11308(m, aD, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	d = aE
f:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aG == 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aH != 10 {
		goto z
	}
	if w != 1 {
		goto A
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if T&65280 == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	y = aJ
	z = x
h:
	*(*int32)(unsafe.Add(a, uint32(z))) = y + 1
g:
	U = i + 1
	aK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if U != aK {
		goto B
	}
	V = 0
C:
	W = V
	goto v
w:
	as = *(*int32)(unsafe.Add(a, _consts[58]))
	if as != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+28))
	au = Fn11264(m, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = Fn11308(m, aw, b+8)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto x
y:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k != 0 {
		goto D
	}
	aB = Fn11307(m, S, Q, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = aB
	goto f
D:
	az = Fn11292(m, S, k, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	d = az
	goto f
z:
	y = w
	z = e
	goto h
A:
	y = w
	z = e
	goto h
B:
	V = U
	goto C
}
func Fn7520(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, U, y, V, z, W, X, s, Y, Z, aa, ab, A, B, C, D int32
	var t, ac, ad, ae, E, F, af, u, G, ag, e, f, g, h, ah, H int32
	var ai, i, j, aj, b, ak, k, I, al, J, K, L, l, c, N, O int32
	var am, P, an, n, v, Q, ao, ap, aq, w, ar, o, R, S, p, q int32
	var as, T, at, r, d, au, av, aw, ax, ay, az, aA int32
	var aB, aC int64
	_ = ax
	x = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U != 3 {
		goto g
	}
	z = l0 + 48
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W == 9 {
		goto h
	}
i:
	A = 1
	B = *(*int32)(unsafe.Add(a, _consts[48]))
	if B != 0 {
		goto j
	}
	C = 9
k:
	if B != 0 {
		goto l
	}
	D = 14
m:
	e = C
	f = z
	g = A
	h = D
b:
	Fn9530(m, e, g, 0, h, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	return
n:
	H = 16
	ai = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(G)))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+24))
	b = Fn9493(m, aj, H, i)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if k == 0 {
		r = i
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if k != 1 {
		goto o
	}
	p = i
	q = I
p:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if as == 0 {
		r = p
		goto c
	}
	aC = *(*int64)(unsafe.Add(a, uint32(q)))
	T = b + p<<4
	at = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(T))) = aC
	r = p + 1
c:
	d = Fn7514(m, u+H, ai, b, r, -1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn9443(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if d != 0 {
		goto q
	}
d:
	return
g:
	y = 3
	Fn9529(m, y, y)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		e = 1
		f = x
		g = x
		h = 0
		goto b
	}
a:
	return
e:
	t = l0 - -64
	ac = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ad == 6 {
		goto r
	}
	E = 2
	F = Fn9547(m, t, E)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if F != 0 {
		u = F
		goto f
	}
	e = 9
	f = t
	g = E
	h = 4
	goto b
h:
	X = *(*int32)(unsafe.Add(a, _consts[59]))
	s = *(*int32)(unsafe.Add(a, uint32(z)))
	Y = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if X == Y {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[60]))
	aa = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if Z == aa {
		goto e
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto i
j:
	C = A
	goto k
l:
	D = 0
	goto m
f:
	G = l0 + 80
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ag == 7 {
		goto n
	}
	e = 9
	f = G
	g = 3
	h = 6
	goto b
r:
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	u = ae
	goto f
o:
	al = *(*int32)(unsafe.Add(a, uint32(j)+8))
	J = 1
	K = al << (uint(J) % 32) & 8
	L = K ^ 24
	l = i
	c = I
	N = k & -2
s:
	O = c + 8
	am = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if am != 0 {
		goto t
	}
	n = l
u:
	v = c + (0 - K)
	Q = v + 32
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if ao != 0 {
		goto v
	}
	o = n
w:
	R = c + L + L
	S = N - 2
	if S != 0 {
		l = o
		c = R
		N = S
		goto s
	}
	if k&J == 0 {
		r = o
		goto c
	}
	p = o
	q = R
	goto p
t:
	aB = *(*int64)(unsafe.Add(a, uint32(c)))
	P = b + l<<4
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(P))) = aB
	n = l + 1
	goto u
v:
	ap = *(*int32)(unsafe.Add(a, uint32(v+24)))
	aq = *(*int32)(unsafe.Add(a, uint32(v+28)))
	w = b + n<<4
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	o = n + 1
	goto w
q:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = Fn9245(m, ac, d+16, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = az
	Fn9443(m, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7585(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, P, f, Q, R, o, s, S, t, T, U, g, V, W, X, Y int32
	var u, v, w, x, y, j, Z, z, aa, ab, p, k, l, b, A, ac int32
	var B, ad, C, ae, D, af, ag, E, F, G, ah, H, ai, I, J, K int32
	var aj, L, ak, al, am, an, ao, ap, aq, ar, as, at, au, d, N, h int32
	var i, O, q, r, av, n, aw, ax, e int32
	c = 0
	P = m.G0
	f = P - 16
	m.G0 = f
	Q = Fn9240(m, l0, f+12, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 4 {
		e = c
		goto c
	}
	if l1 != 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	t = S
h:
	T = Fn9253(m, l0, t-8, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		e = c
		goto c
	}
	g = Fn9462(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9240(m, l0, g, 2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 2 {
		goto i
	}
	u = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.B2i32(l1 != u)))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.B2i32(l1 == u)))))
	x = v | w<<8
	y = x * 12
	j = Fn9491(m, g, y+6)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = y + 4
	aa = Fn9240(m, l0, j+2, z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == z {
		goto j
	}
	Fn9443(m, j)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	e = c
c:
	m.G0 = f + 16
	return e
a:
	return 0
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = 8
	t = int32(uint32((o^base.I32_rotr(o, int32(16)))&-16711936)>>(uint(s)%32)) ^ base.I32_rotr(o, s)
	goto h
i:
	Fn9443(m, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = c
	goto c
j:
	if x != 0 {
		goto k
	}
	q = c
	r = c
l:
	Fn9443(m, j)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if q == 0 {
		e = c
		goto c
	}
	if r == 0 {
		e = c
		goto c
	}
	n = Fn9498(m, 1, 24)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = r
	e = n
	goto c
k:
	p = 0
	k = c
	l = c
m:
	b = p + j
	if l1 != 0 {
		goto n
	}
	A = 3
o:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b+A))))
	if l1 != 0 {
		goto p
	}
	B = 2
q:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b+B))))
	if l1 != 0 {
		goto r
	}
	C = 4
s:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b+C))))
	if l1 != 0 {
		goto t
	}
	D = 5
u:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b+D))))
	switch ae | af<<8 - 1 {
	case 0, 5:
		goto v
	default:
		h = k
		i = l
	case 2:
		goto w
	case 3:
		goto x
	case 7:
		goto y
	case 8:
		goto z
	}
d:
	O = p + 12
	if w*3072+v*12 != O {
		p = O
		k = h
		l = i
		goto m
	}
	q = h
	r = i
	goto l
n:
	A = 2
	goto o
p:
	B = 3
	goto q
b:
	N = (ac<<8 | ad) & 65535
	switch N - 256 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	switch N - 40962 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		h = k
		i = l
		goto d
	}
z:
	if l1 != 0 {
		goto A
	}
	au = *(*int32)(unsafe.Add(a, uint32(b+10)))
	d = au
	goto b
x:
	if l1 != 0 {
		goto B
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b+10)))
	d = ap
	goto b
y:
	I = b + 10
	J = b + 11
	if l1 != 0 {
		goto C
	}
	K = J
D:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if l1 != 0 {
		goto E
	}
	L = I
F:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	d = base.I32_extend16_s(aj<<8 | ak)
	goto b
w:
	E = b + 10
	F = b + 11
	if l1 != 0 {
		goto G
	}
	G = F
H:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if l1 != 0 {
		goto I
	}
	H = E
J:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	d = ah<<8 | ai
	goto b
v:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	d = ag
	goto b
r:
	C = 5
	goto s
t:
	D = 4
	goto u
G:
	G = E
	goto H
I:
	H = F
	goto J
C:
	K = I
	goto D
E:
	L = J
	goto F
B:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	d = al | (am<<16 | an<<24 | ao<<8)
	goto b
A:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	d = aq | (ar<<16 | as<<24 | at<<8)
	goto b
f:
	h = k
	i = d
	goto d
e:
	h = d
	i = l
	goto d
}
func Fn7777(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, r, e, c, s, d, t, u, h, v, w, i, f, x, j int32
	var y, z, n, A, k, B, o, F, l, p, q, C, D, G, H, I int32
	var g, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af int32
	E = m.G0
	b = E - 16
	m.G0 = b
	r = 56
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = int32(uint32(e)>>3) & 63
	if uint32(c) < uint32(r) {
		s = r
	} else {
		s = 120
	}
	d = s - c
	t = d << 3
	u = t + e
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = u
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = h + int32(uint32(d)>>29) + base.B2i32(uint32(u) < uint32(t))
	v = 16
	w = -16711936
	i = 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32((e^base.I32_rotr(e, v))&w)>>(uint(i)%32)) ^ base.I32_rotr(e, i)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32((h^base.I32_rotr(h, v))&w)>>(uint(i)%32)) ^ base.I32_rotr(h, i)
	f = 64 - c
	if uint32(f) <= uint32(d) {
		x = l1 + 28
		if f != 0 {
			base.MemoryCopy(m, x+c, int32(23082608), f)
		} else {
		}
		Fn7776(m, l1, x)
		a = m.M
		if uint32(c^127) < uint32(d) {
			j = f
			for {
				Fn7776(m, l1, j+23082608)
				a = m.M
				y = j - -64
				if uint32(j+127) < uint32(d) {
					j = y
					continue
				}
				break
				break
			}
			z = y
		} else {
			z = f
		}
		n = z
		A = 0
	} else {
		n = 0
		A = c
	}
	k = l1 + 28
	B = d - n
	if B != 0 {
		base.MemoryCopy(m, A+k, n+23082608, B)
	} else {
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = o - -64
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = F + base.B2i32(4294967231 < uint32(o))
	l = int32(uint32(o)>>3) & 63
	if 56 <= uint32(l) {
		p = 64 - l
		if p != 0 {
			base.MemoryCopy(m, l+k, b+8, p)
		} else {
		}
		Fn7776(m, l1, k)
		a = m.M
		q = p
		C = 0
	} else {
		q = 0
		C = l
	}
	D = 8 - q
	if D != 0 {
		base.MemoryCopy(m, C+k, b+8+q, D)
	} else {
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(G)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = 8
	J = int32(uint32(I) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(L)
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = int32(uint32(O) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(R)
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = int32(uint32(T) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(W)
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = int32(uint32(Y) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(ab)
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = int32(uint32(ad) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(af)
	base.MemoryFill(m, l1, int32(0), int32(92))
	m.G0 = b + 16
	return
}
func Fn7781(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, F, b, r, G, g, H, I, s, J, K, h, L, N, t, O int32
	var P, i, Q, R, u, S, T, v, w, x, y, e, U, V, W, X int32
	var z, Y, Z, aa, ab, ac, ad, ae, A, B, af, c, ag, d, ah, ai int32
	var aj, ak, al, am, C, an, ao, f, ap, aq, ar, as, at, au, D, av int32
	var aw, ax, ay, E, az, aA, aB, aC, aD, aE, aF, aG, j, k, l, n int32
	var o, p, aH int32
	_, _, _, _ = aj, al, aq, at
	q = 0
	F = m.G0
	b = F - 304
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(r-5) <= 4294967293 {
		goto g
	}
	g = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 4 {
		goto h
	}
	s = 1
	J = Fn9553(m, g, b+300, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		j = g
		k = s
		goto c
	}
i:
	h = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 4 {
		goto j
	}
	t = 2
	O = Fn9553(m, h, b+296, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		j = h
		k = t
		goto c
	}
k:
	i = l0 + 80
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if Q == 4 {
		goto l
	}
	u = 3
	S = Fn9553(m, i, b+292, u)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		j = i
		k = u
		goto c
	}
m:
	v = 0
	if r == 3 {
		e = v
		goto d
	}
	w = l0 + 96
	x = 9
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if y == x {
		goto n
	}
	if y == 1 {
		e = v
		goto d
	}
	l = w
	n = 4
	o = x
	p = 15
e:
	Fn9530(m, o, n, 0, p, l)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
b:
	m.G0 = b + 304
	return
g:
	Fn9529(m, 3, 4)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		l = q
		n = q
		o = 1
		p = 0
		goto e
	}
a:
	return
c:
	l = j
	n = k
	o = 9
	p = 0
	goto e
h:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = I
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = N
	goto k
l:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = R
	goto m
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+300))
	V = *(*int32)(unsafe.Add(a, uint32(b)+296))
	W = Fn12012(m, U, V, b+284)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto o
	}
	Fn9213(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if e != 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, _consts[61]))
	if A != 0 {
		c = A
		goto f
	}
	B = Fn9271(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = B
	c = B
f:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+284))
	d = Fn8978(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if d == 0 {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+288))
	f = Fn8978(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if f == 0 {
		goto r
	}
	aw = Fn11261(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aw
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(d)+64)))
	E = 16
	az = ay | E
	*(*uint16)(unsafe.Add(a, uint32(d)+64)) = uint16(az)
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(f)+64)))
	aB = aA | E
	*(*uint16)(unsafe.Add(a, uint32(f)+64)) = uint16(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(d)+88))
	Fn9594(m, l1, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+88))
	Fn9594(m, l1, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn9214(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
n:
	e = w
	goto d
o:
	z = *(*int32)(unsafe.Add(a, _consts[53]))
	Y = Fn8977(m, z, b+16, 256)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	Fn8929(m, 0, 2, 8577841, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	ac = *(*int32)(unsafe.Add(a, _consts[62]))
	ad = Fn11511(m, e, 8435396, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = ad
	goto f
q:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+284))
	aj = Fn12030(m, ai)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+288))
	al = Fn12030(m, ak)
	a = m.M
	Fn9214(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	C = 0
	Fn8929(m, C, 2, 8595299, C)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	aq = Fn9235(m, d, 3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+288))
	at = Fn12030(m, as)
	a = m.M
	Fn9214(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	D = 0
	Fn8929(m, D, 2, 8595299, D)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn7845(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, b, j, Q, q, R, S, T, w, U, x, y, V, W, k, c int32
	var l, X, r, Y, Z, aa, z, ab, A, ac, ad, s, n, B, C, f int32
	var g, t, D, ae, o, E, af, F, G, ag, p, H, ah, ai, I, J int32
	var d, e, aj, ak, al, am, h, an, K, ao, i, ap, L, u, N, O int32
	var aq, v, ar int32
	P = m.G0
	b = P - 288
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Q == 6 {
		k = l1
		c = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	if q&65280 != 0 {
		goto g
	}
	w = q
h:
	if w&255 == 6 {
		goto i
	}
	x = b + 16
	y = Fn9559(m, x, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if y != 0 {
		k = x
		c = y
		goto c
	}
	Fn9535(m, 1, 4, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	N = b + 16
	O = l2
j:
	Fn11805(m, N)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	v = O
k:
	if v == b {
		goto l
	}
f:
	m.G0 = b + 288
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if X == 6 {
		s = l2
		n = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if r&65280 != 0 {
		goto m
	}
	z = r
n:
	if z&255 == 6 {
		goto o
	}
	A = Fn9559(m, b, 2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if A != 0 {
		s = b
		n = A
		goto d
	}
	Fn9535(m, 2, 4, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	u = b
p:
	if k != b+16 {
		v = u
		goto k
	}
	N = k
	O = u
	goto j
g:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	w = T
	goto h
i:
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = b + 16
	c = U
	goto c
a:
	return
d:
	B = 16
	C = n + B
	f = c + B
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = f + g
	D = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if D == 1 {
		goto q
	}
	Fn7836(m, C, D, b+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if g == 0 {
		d = f
		goto b
	}
	p = f
	H = g
r:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+(b+32)))))
	if ai == 0 {
		d = p
		goto b
	}
	I = 1
	J = H - I
	if J != 0 {
		p = p + I
		H = J
		goto r
	}
s:
	d = t
b:
	e = t - d
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == aj {
		goto t
	}
	if d == t {
		goto u
	}
	h = Fn9490(m, e&-8+24)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	K = h + 16
	if e != 0 {
		goto v
	}
w:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(K+e))) = uint8(ao)
	i = h
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ap&64 != 0 {
		goto x
	}
	L = 262
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	u = s
	goto p
m:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Z + 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	z = aa
	goto n
o:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	s = b
	n = ab
	goto d
q:
	if g == 0 {
		d = f
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	o = f
	E = g
z:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if af != ae {
		d = o
		goto b
	}
	F = 1
	G = E - F
	if G != 0 {
		o = o + F
		E = G
		goto z
	}
	goto s
t:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ak&64 != 0 {
		i = c
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
	i = c
	goto e
u:
	am = *(*int32)(unsafe.Add(a, _consts[63]))
	i = am
	goto e
v:
	base.MemoryCopy(m, K, d, e)
	goto w
x:
	L = 6
	goto y
l:
	Fn11805(m, v)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn7884(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, U, b, v, V, o, W, X, w, x, Y, d, p, Z, aa, y int32
	var ab, ac, q, z, A, B, C, D, ad, ae, r, s, t, E, F, G int32
	var H, af, ag, e, j, f, u, I, J, K, ah, g, h, L, N, O int32
	var P, Q, c, ai, aj, R, i, ak, S, al, am, an, ao, k, ap, T int32
	var l int32
	n = 0
	U = m.G0
	b = U - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v&-2 != 2 {
		goto j
	}
	o = l0 + 48
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W == 6 {
		goto k
	}
	w = 1
	x = Fn9547(m, o, w)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if x != 0 {
		d = x
		goto d
	}
	r = 4
	s = o
	t = w
e:
	E = r
	F = s
	G = t
	H = 9
l:
	Fn9530(m, H, G, 0, E, F)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
m:
	m.G0 = b + 16
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f < 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(f) <= uint32(K) {
		g = f
		h = K
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	l = 6
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	goto m
o:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = ag
	j = 0
	goto b
j:
	Fn9529(m, 2, 3)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		E = 0
		F = n
		G = n
		H = 1
		goto l
	}
a:
	return
d:
	p = l0 - -64
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Z == 4 {
		goto p
	}
	y = 2
	ab = Fn9553(m, p, b+8, y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto g
	}
	r = 0
	s = p
	t = y
	goto e
k:
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	d = X
	goto d
g:
	if v == 2 {
		goto q
	}
	q = l0 + 80
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if z != 4 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	e = C
	j = 0
	goto b
p:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	goto g
q:
	e = 0
	j = 1
	goto b
s:
	D = 3
	ad = Fn9553(m, q, b+12, D)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto o
	}
	r = A
	s = q
	t = D
	goto e
r:
	A = 1
	if z != A {
		goto s
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	e = B
	j = 1
	goto b
f:
	if j == 0 {
		goto t
	}
	c = h - g
h:
	if h == c {
		goto u
	}
	R = g + d + 16
	if 2 <= uint32(c) {
		goto v
	}
	if c == 0 {
		goto w
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ao = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[64])))
	k = ao
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ap&64 != 0 {
		goto x
	}
	T = 262
y:
	l = T
	goto c
n:
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = 0
	if uint32(I-f) <= uint32(u) {
		goto z
	}
	J = I
A:
	g = J
	h = u
	goto f
z:
	J = u + f
	goto A
t:
	if e < 0 {
		goto B
	}
	P = h - g
	if uint32(e) < uint32(P) {
		goto C
	}
	Q = P
D:
	c = Q
	goto h
B:
	L = h - g
	N = 0
	if uint32(N-e) <= uint32(L) {
		goto E
	}
	O = N
F:
	c = O
	goto h
E:
	O = L + e
	goto F
C:
	Q = e
	goto D
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ai&64 != 0 {
		l = 6
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
	l = 262
	goto c
v:
	i = Fn9493(m, c, 1, 24)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	S = i + 16
	if c != 0 {
		goto G
	}
H:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(c+S))) = uint8(al)
	k = i
	goto i
G:
	base.MemoryCopy(m, S, R, c)
	goto H
w:
	am = *(*int32)(unsafe.Add(a, _consts[63]))
	k = am
	goto i
x:
	T = 6
	goto y
}
func Fn7920(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, A, B, T, o, U, V, C, D, W, c, p, E, F, G, H int32
	var X, q, r, s, t, Y, h, n, u, I, e, v, J, Z, K, aa int32
	var L, N, i, O, ab, ac, w, f, ad, d, b, P, ae, af, ag, j int32
	var ah, x, y, ai, aj, ak, g, k, l, Q, R, S, al int32
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(A-3) <= 4294967293 {
		goto h
	}
	o = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 6 {
		goto i
	}
	C = 1
	D = Fn9547(m, o, C)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if D != 0 {
		c = D
		goto d
	}
	q = 9
	r = o
	s = 4
	t = C
e:
	Fn9530(m, q, t, 0, s, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ab&64 != 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	return
m:
	h = base.B2i32(H != 0)
	goto b
n:
	h = 0
	goto b
h:
	B = 1
	Fn9529(m, B, 2)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		q = B
		r = z
		s = 0
		t = z
		goto e
	}
a:
	return
d:
	p = 1
	if A == p {
		h = p
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 3 {
		h = p
		goto b
	}
	F = 2
	if E == F {
		goto n
	}
	G = l0 - -64
	H = Fn9550(m, G, 2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if H != 2 {
		goto m
	}
	q = 9
	r = G
	s = F
	t = 2
	goto e
i:
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	c = V
	goto d
o:
	if h != 0 {
		goto p
	}
	w = 4
q:
	f = Fn9504(m, i, w, n&-8+24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if f != 0 {
		goto r
	}
s:
	return
j:
	u = c + 16
	I = u + n
	e = u
	v = 0
t:
	J = 10
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch Z - J {
	case 0:
		goto u
	default:
		N = e
		i = v
	case 3:
		K = J
		goto f
	}
v:
	O = N + 1
	if uint32(O) < uint32(I) {
		e = O
		v = i
		goto t
	}
	if i != 0 {
		goto o
	}
	goto k
f:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aa == K {
		goto w
	}
	L = e
x:
	N = L
	i = v + 1
	goto v
u:
	K = 13
	goto f
w:
	L = e + 1
	goto x
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
p:
	w = 6
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w*i + n
	d = f + 16
	b = u
y:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch P - 10 {
	case 0, 3:
		goto z
	default:
		g = d
		k = b
		l = P
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(l)
	Q = 1
	R = g + Q
	S = k + Q
	if uint32(S) < uint32(I) {
		d = R
		b = S
		goto y
	}
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto s
z:
	ae = 114
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ae)
	af = 25148
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(af)
	if h != 0 {
		goto A
	}
	j = d + 3
B:
	ah = 62
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ah)
	x = j + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch y - 10 {
	case 0:
		goto C
	default:
		g = x
		k = b
		l = y
		goto c
	case 3:
		goto D
	}
A:
	ag = 12064
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(ag)
	j = d + 5
	goto B
g:
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(y)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	g = j + 2
	k = b + 1
	l = ak
	goto c
C:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aj == 13 {
		goto g
	}
	g = x
	k = b
	l = 10
	goto c
D:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ai == 10 {
		goto g
	}
	g = x
	k = b
	l = 13
	goto c
}
func Fn8010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, E, b, p, F, q, i, r, G, H, s, e, I, t, j, J int32
	var K, L, u, N, v, O, w, k, P, l, Q, R, x, y, f, S int32
	var T, c, U, z, n, A, V, W, X, Y, Z, aa, B, ab, ac, d int32
	var ad, o, ae, af, ag, C, ah, D, ai, aj, ak, al, am, an, g int32
	_, _ = X, af
	h = 0
	E = m.G0
	b = E - 32
	m.G0 = b
	if l2 != 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, _consts[65]))
	if q == 0 {
		g = h
		goto b
	}
	i = Fn28022(m, l0)
	a = m.M
	r = Fn11258(m, q, l0, i)
	a = m.M
	if r != 0 {
		goto h
	}
	H = Fn28022(m, l0)
	a = m.M
	s = Fn28010(m, l0, 46, H+1)
	a = m.M
	if s == 0 {
		goto i
	}
	e = Fn9493(m, i, 1, 3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	t = i + 1
	if t != 0 {
		goto j
	}
k:
	if e == 0 {
		goto l
	}
	j = e + (s - l0)
m:
	J = 42
	*(*uint16)(unsafe.Add(a, uint32(j)+1)) = uint16(J)
	K = *(*int32)(unsafe.Add(a, _consts[65]))
	L = Fn28022(m, e)
	a = m.M
	u = Fn11258(m, K, e, L)
	a = m.M
	if u != 0 {
		goto n
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(v)
	O = Fn28022(m, e)
	a = m.M
	w = Fn28010(m, e, 46, O+1)
	a = m.M
	if w != 0 {
		j = w
		goto m
	}
	k = v
d:
	Fn9443(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = k
e:
	Q = Fn9574(m, b+16, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == -1 {
		g = h
		goto b
	}
	x = 0
	y = 2
	f = Fn9155(m, 23084288, x, x, y, y)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn9603(m, b+16, 8823613, 10, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if l1 != 0 {
		goto o
	}
	Fn9601(m, b+16, 8531755, 6)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
p:
	d = Fn9465(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 7310575183467867759
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	af = Fn10041(m, ae, d, b, o, o)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C&64 != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	D = ah - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto c
	}
	if C&128 != 0 {
		goto q
	}
	Fn9443(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch aj {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	Fn11805(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 776
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = an
	g = f
b:
	m.G0 = b + 32
	return g
g:
	p = 0
	Fn8929(m, p, 2, 8701246, p)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		g = h
		goto b
	}
a:
	return 0
h:
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	l = G
	goto e
i:
	l = 0
	goto e
j:
	base.MemoryCopy(m, e, l0, t)
	goto k
l:
	k = 0
	goto d
n:
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	k = N
	goto d
o:
	c = Fn9490(m, 24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	z = 6
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	base.MemoryCopy(m, c+16, int32(8531755), z)
	*(*uint8)(unsafe.Add(a, uint32(c+22))) = uint8(n)
	A = *(*int32)(unsafe.Add(a, uint32(b+16)))
	V = *(*int32)(unsafe.Add(a, uint32(A)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+24))
	X = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, c, l1, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Z&64 != 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aa - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto f
	}
	Fn9443(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	goto p
q:
	Fn28045(m, d)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	Fn9157(m, f)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn11805(m, b+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	g = 0
	goto b
}
func Fn8154(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, W, d, l, X, f, Y, g, r, c, Z, h, aa, s, ab, n int32
	var o, t, u, v, i, w, j, x, ac, y, z, ad, ae, af, A, B int32
	var p, k, b, C, ag, ah, D, E, ai, aj, F, G, ak, al, H, I int32
	var am, an, J, K, ao, ap, L, N, aq, ar, O, P, as, at, Q, R int32
	var au, av, S, aw, ax, T, U, ay, az, e, aA, aB, aC, aD, aE, aF int32
	var V int32
	_ = aE
	q = 0
	W = m.G0
	d = W - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(l) {
		goto g
	}
	if l == 0 {
		goto h
	}
	g = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 8 {
		goto i
	}
	y = r
j:
	if y&255 == 1 {
		A = q
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[66]))
	if z == 0 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Fn9530(m, 4, 1, ae+16, 0, g)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
g:
	Fn9529(m, 0, 2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = 0
	Fn9530(m, 1, f, f, f, f)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		goto b
	}
a:
	return
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = b + 32
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if ag == 10 {
		goto l
	}
	D = C
m:
	E = b + 48
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if ai == 10 {
		goto n
	}
	F = E
o:
	G = b - -64
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if ak == 10 {
		goto p
	}
	H = G
q:
	I = b + 80
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if am == 10 {
		goto r
	}
	J = I
s:
	K = b + 96
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if ao == 10 {
		goto t
	}
	L = K
u:
	N = b + 112
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if aq == 10 {
		goto v
	}
	O = N
w:
	P = b + 128
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if as == 10 {
		goto x
	}
	Q = P
y:
	R = b + 144
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if au == 10 {
		goto z
	}
	S = R
A:
	if p != 0 {
		goto B
	}
	T = 0
C:
	U = Fn8195(m, T, D, F, H, J, L, O, Q, S, k)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if U == 0 {
		goto D
	}
	aD = *(*int32)(unsafe.Add(a, _consts[66]))
	aE = Fn9574(m, l1, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(V-4))) = U
	*(*int32)(unsafe.Add(a, uint32(V-8))) = 23096788
	goto b
h:
	p = q
	k = 0
	goto f
e:
	if l == 2 {
		goto E
	}
	B = 0
F:
	p = A
	k = B
	goto f
c:
	A = g
	goto e
i:
	c = *(*int32)(unsafe.Add(a, _consts[66]))
	if c == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if h == c {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aa&1 != 0 {
		goto G
	}
	v = h
H:
	i = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(i == c)
	if i == c {
		j = w
		goto d
	}
	if i != 0 {
		v = i
		goto H
	}
	j = w
d:
	x = j
I:
	if x != 0 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	y = ac
	goto j
G:
	s = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if s == 0 {
		goto J
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+288))
	n = ab
	o = s - 1
K:
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	u = base.B2i32(t == c)
	if t == c {
		j = u
		goto d
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto K
	}
	j = u
	goto d
J:
	x = 0
	goto I
k:
	Fn9530(m, 9, 1, 0, 19, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
E:
	B = l0 - -64
	goto F
l:
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ah + 8
	goto m
n:
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	F = aj + 8
	goto o
p:
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	H = al + 8
	goto q
r:
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	J = an + 8
	goto s
t:
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	L = ap + 8
	goto u
v:
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	O = ar + 8
	goto w
x:
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = at + 8
	goto y
z:
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	S = av + 8
	goto A
B:
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw-4)))
	T = ax
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(d))) = 23161624
	if k == 0 {
		goto L
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aA != 0 {
		goto M
	}
	Fn11806(m, e+8)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 7
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 23161624
	goto b
L:
	Fn11805(m, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
M:
	Fn9637(m, e, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var R, s, t, u, c, S, T, U, V, W, X, Y, Z, aa, ab, v int32
	var w, ac, x, ad, ae, af, ag, ah, y, ai, z, d, j, h, aj, A int32
	var B, ak, C, g, al, D, k, i, E, b, F, am, an, ao, ap, aq int32
	var ar, G, H, as, at, au, av, I, l, aw, ax, J, K, L, n, e int32
	var o, ay, az, aA, N, p, aB, aC, O, q, aD, aE, f, aF, P, Q int32
	var r, aG, aH, aI, aJ, aK, aL, aM, aN int32
	if l4 <= 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if R == 0 {
		goto b
	}
	if l4 != 1 {
		goto e
	}
	w = 0
f:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = l5 + w<<2
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	ae = *(*int32)(unsafe.Add(a, uint32(x)+4))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.T0[af].(func(*base.Module, int32, int32, int32))(m, ac, ad, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ah == 0 {
		goto g
	}
	B = Fn8362(m, l0, l1, l3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if l8 == 0 {
		goto h
	}
	g = Fn9493(m, l6, 8, 4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	D = 0
	if D < l6 {
		goto i
	}
	n = D
j:
	*(*int32)(unsafe.Add(a, uint32(g+n<<2))) = 0
	e = g
	o = n
k:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.T0[az].(func(*base.Module, int32, int32, int32))(m, ay, B, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if e == 0 {
		goto l
	}
	if o <= 0 {
		q = e
		goto d
	}
	N = o
	p = e
m:
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn9443(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	O = N - 1
	if O != 0 {
		N = O
		p = p + 4
		goto m
	}
	q = e
d:
	Fn9443(m, q)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
l:
	Fn9443(m, B)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
n:
	return
e:
	s = 1
	t = l4 & 2147483646
	u = t
	c = l5
o:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(c+4)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.T0[V].(func(*base.Module, int32, int32, int32))(m, S, T, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Z = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.T0[aa].(func(*base.Module, int32, int32, int32))(m, X, Y, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	v = u - 2
	if v != 0 {
		u = v
		c = c + 16
		goto o
	}
	if l4&s == 0 {
		goto b
	}
	w = t << (uint(s) % 32)
	goto f
a:
	return
c:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aF == 47 {
		goto p
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.T0[y].(func(*base.Module, int32, int32, int32))(m, aM, f, d-f+1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	return
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if y == 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(ai)+36))
	d = *(*int32)(unsafe.Add(a, uint32(z)+16))
	j = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if uint32(d) <= uint32(j) {
		f = d
		goto c
	}
	h = d
q:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aj == 60 {
		f = h
		goto c
	}
	A = h - 1
	if uint32(j) < uint32(A) {
		h = A
		goto q
	}
	f = j
	goto c
h:
	C = 0
	e = C
	o = C
	goto k
i:
	k = 2
	i = g
	E = l6
	b = l8
r:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if am != 0 {
		goto s
	}
	aq = Fn9499(m, F)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	G = aq
t:
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	H = *(*int32)(unsafe.Add(a, uint32(b+12)))
	as = *(*int32)(unsafe.Add(a, uint32(b+16)))
	at = Fn9500(m, H, as-H)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = at
	av = *(*int32)(unsafe.Add(a, _consts[58]))
	if av != 0 {
		goto u
	}
	K = k + 2
	L = E - 1
	if L != 0 {
		k = K
		i = i + 8
		E = L
		b = b + 20
		goto r
	}
	n = K - 2
	goto j
s:
	an = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ao = Fn8362(m, l0, F, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	G = ao
	goto t
u:
	I = k
	l = g
v:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn9443(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	J = I - 1
	if J != 0 {
		I = J
		l = l + 4
		goto v
	}
	q = g
	goto d
p:
	P = d - f
	Q = P + 1
	r = Fn9500(m, f, Q)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 62
	*(*uint8)(unsafe.Add(a, uint32(r+P))) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.T0[aJ].(func(*base.Module, int32, int32, int32))(m, aI, r, Q)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn9443(m, r)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	return
}
func Fn8890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, c, D, E, F, G, g, H, I, i, p, d, q, r, j, k int32
	var J, s, K, L, b, N, O, P, Q, R, S, T, U, V, W, t int32
	var u, l, X, Y, v, Z, aa, n, w, o, x, e, f, y, ab, ac int32
	var ad, ae, af, ag, ah, ai, z, A, B, aj, h int32
	var ak, al, am, an int64
	C = m.G0
	c = C - 16
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(D)+56))
	F = m.T0[E].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, c+12, 4, l3, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 1 {
		h = 1
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l2)+4)) = uint8(g)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	i = H | I<<16
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	p = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if p != 1 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, _consts[68]))
	if d == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q != 4 {
		goto g
	}
h:
	al = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = al + 1
d:
	if l3 == 0 {
		goto e
	}
	if p == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if r != 4 {
		goto i
	}
j:
	an = *(*int64)(unsafe.Add(a, uint32(l3)+32))
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = an + 1
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if J != 0 {
		goto k
	}
	if k&255 != g {
		goto l
	}
	s = g
m:
	K = s + 1
	*(*uint8)(unsafe.Add(a, uint32(j)+24)) = uint8(K)
	h = 0
c:
	m.G0 = c + 16
	return h
a:
	return 0
g:
	ak = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ak + 4
	if q == 3 {
		goto d
	}
	goto h
i:
	am = *(*int64)(unsafe.Add(a, uint32(l3)+40))
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = am + 4
	if r == 3 {
		goto e
	}
	goto j
l:
	if i != 0 {
		goto n
	}
	z = k
	A = g
	B = 0
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(c))) = z & 255
	Fn11872(m, 2, 8427598, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = 1
	goto c
k:
	s = k
	goto m
n:
	L = *(*int32)(unsafe.Add(a, _consts[69]))
	b = m.T0[L].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+56))
	R = m.T0[Q].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, b, O, l3, l4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto f
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if T != 255 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+520)) = 2000
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	V = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(l4)+513)) = V
	W = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	*(*uint8)(unsafe.Add(a, uint32(l4)+517)) = uint8(W)
	t = 1
	u = 0
	l = U - t
	if uint32(l) < 3 {
		f = u
		goto b
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	*(*int32)(unsafe.Add(a, uint32(l4)+520)) = X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Y != 35 {
		goto p
	}
	if uint32(l) < 8 {
		f = u
		goto b
	}
	v = l4 + 513
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(v))) = aa
	n = b + 9
q:
	w = 0
	o = b + 1 - n + l
	if o == w {
		f = w
		goto b
	}
	x = 512
	if x <= o {
		goto r
	}
	e = o
s:
	if e == 0 {
		f = e
		goto b
	}
	base.MemoryCopy(m, l4, n, e)
	f = e
b:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+518)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(f+l4))) = uint8(y)
	ab = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[ab].(func(*base.Module, int32))(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	h = t
	goto c
f:
	ad = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[ad].(func(*base.Module, int32))(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+24)))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = ah
	A = af
	B = ai
	goto o
p:
	n = b + 3
	goto q
r:
	e = x
	goto s
}
func Fn9258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, K, b, L, N, O, P, Q, R, S, T, U, V, t, u, W int32
	var v, w, X, Y, Z, aa, ab, ac, ad, x, l, ae, h, n, y, z int32
	var af, o, ag, A, B, ah, ai, C, aj, p, ak, al, am, q, d, D int32
	var E, F, G, i, an, H, j, e, k, ao, ap, r, aq, ar, as, at int32
	var au, av, f, aw, I, J, s, c int32
	_ = am
	g = 0
	K = m.G0
	b = K - 8240
	m.G0 = b
	if l2 == g {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L == 23128220 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if N == 23128220 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if O != P {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if Q != R {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if V != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if t == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if u == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if W != 0 {
		goto a
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if v == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if w == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if X != 0 {
		goto a
	}
g:
	Y = Fn9143(m, l0, 4, b+48, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if Y != 0 {
		goto a
	}
	aa = Fn9143(m, l1, 4, b+16, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	if aa != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac != 1 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ad != 1 {
		goto e
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	l = l1 + 66
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch ae - 97 {
	case 0:
		goto l
	default:
		B = -1
	case 2:
		goto m
	case 17:
		n = x
		y = 1
		goto h
	case 22:
		goto n
	case 23:
		goto o
	}
p:
	if B != 0 {
		goto e
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if ah&1 != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	ai = *(*int32)(unsafe.Add(a, _consts[73]))
	C = m.T0[ai].(func(*base.Module, int32, int32, int32, int32) int32)(m, b+48, b+16, l2, b+12)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = p + ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = p + al
	if l3 == 0 {
		c = C
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	c = C
b:
	m.G0 = b + 8240
	return c
k:
	if l3 == 0 {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	c = g
	goto b
a:
	am = base.B2i32(l2 != -1)
	if l2 != -1 {
		goto q
	}
	q = 0
r:
	d = g
i:
	D = 8192
	E = q - d
	if uint32(D) <= uint32(E) {
		goto s
	}
	F = E
t:
	if l2 != -1 {
		goto u
	}
	G = 8192
v:
	i = Fn9240(m, l0, b+48, G)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	if i <= 0 {
		goto w
	}
	j = i + d
	e = i
	k = b + 48
x:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap == 0 {
		goto y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ar != 0 {
		goto z
	}
	au = Fn9244(m, l1, k, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	f = au
A:
	if f == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aw | -2147483648
	if 0 < f {
		goto B
	}
j:
	I = -1
	if l3 == 0 {
		c = I
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = j - e
	c = I
	goto b
c:
	return 0
h:
	if y != 0 {
		goto C
	}
	z = n | 268435456
D:
	af = Fn28013(m, l, 43)
	a = m.M
	if af != 0 {
		goto E
	}
	o = z
F:
	ag = Fn28013(m, l, 110)
	a = m.M
	if ag != 0 {
		goto G
	}
	A = o
H:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = A
	B = 0
	goto p
d:
	n = h
	y = 0
	goto h
m:
	h = 4096
	goto d
o:
	h = 20480
	goto d
l:
	h = 4097
	goto d
n:
	h = 36864
	goto d
C:
	z = 67108864
	goto D
E:
	o = n | 335544320
	goto F
G:
	A = o | 4
	goto H
q:
	q = l2
	goto r
I:
	s = 0
	if l3 == s {
		c = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l2
	c = s
	goto b
s:
	F = D
	goto t
u:
	G = F
	goto v
w:
	if l3 != 0 {
		goto J
	}
K:
	if i != 0 {
		goto L
	}
	H = 0
M:
	c = H
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	goto K
L:
	H = -1
	goto M
N:
	if l2 == -1 {
		d = j
		goto i
	}
	if j != q {
		d = j
		goto i
	}
	goto I
B:
	J = e - f
	if J != 0 {
		e = J
		k = f + k
		goto x
	}
	goto N
y:
	r = 0
	Fn9221(m, l1, r, 8, r, 13, 8837410, r)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	goto j
z:
	as = Fn9236(m, l1, k, e, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	f = as
	goto A
}
func Fn9648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, c, R, u, S, v, d, w, x, y, h, i, z, T, A, U int32
	var B, j, C, k, V, D, E, F, l, n, G, W, H, X, I, o int32
	var J, p, q, K, r, Y, Z, aa, ab, ac, ad, ae, af, f, L, s int32
	var N, O, t, e, ag, b, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, P, at, au, av, Q, aw int32
	var ax, ay int64
	g = m.G0
	c = g + -64
	m.G0 = c
	if l3&1 == 0 {
		goto j
	}
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, _consts[74]))
	v = *(*int32)(unsafe.Add(a, uint32(S)+12))
	d = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if u == d {
		goto l
	}
	D = u
m:
	if D != 9 {
		goto c
	}
	E = l1 + 16
	F = 8875131
	if E == F {
		goto n
	}
	l = E
	n = F
	G = 9
o:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[75]))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[75]))))
	if H == I {
		goto p
	}
	p = H - I
d:
	if p != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q&2 != 0 {
		r = 8477100
		goto e
	}
	if q&1 != 0 {
		r = 8876096
		goto e
	}
	if q&268435456 != 0 {
		goto q
	}
	K = 8514011
r:
	r = K
e:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	Fn11872(m, 8192, 8914184, g+-32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if Z != 6 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if ab&64 != 0 {
		goto f
	}
	Fn9844(m, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ad == 1 {
		goto s
	}
	f = *(*int32)(unsafe.Add(a, _consts[76]))
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 40 <= uint32(L-s) {
		goto t
	}
	N = 56
	O = L - f
	if uint32(O) <= uint32(N) {
		goto u
	}
	t = O
v:
	e = Fn9490(m, t)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, _consts[76])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + t
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 56
	b = e + 16
g:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ay
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ai != 11 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aj&-16781313 | 16777216
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ak != 1 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if al != 0 {
		goto b
	}
	am = Fn11886(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = am
b:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b
	ao = Fn11291(m, l0+132, l1, g+-16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		m.G0 = c - -64
		return b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = av
	if au == 1 {
		goto w
	}
	Q = 64
x:
	Fn11874(m, Q, 9031939, g+-48)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if as == 1 {
		goto z
	}
	P = 64
A:
	Fn11874(m, P, 8761988, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	Fn11874(m, 64, 8970347, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R&1 != 0 {
		goto B
	}
	goto k
l:
	w = 16
	x = l1 + w
	y = v + w
	if x == y {
		goto C
	}
	if d == 0 {
		goto h
	}
	h = x
	i = y
	z = d
D:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[75]))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[75]))))
	if A == B {
		goto E
	}
	k = A - B
i:
	if k == 0 {
		goto y
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = V
	goto m
C:
	k = 0
	goto i
h:
	k = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto i
E:
	j = 1
	C = z - j
	if C != 0 {
		h = h + j
		i = i + j
		z = C
		goto D
	}
	goto h
n:
	p = 0
	goto d
F:
	p = 0
	goto d
p:
	o = 1
	J = G - o
	if J != 0 {
		l = l + o
		n = n + o
		G = J
		goto o
	}
	goto F
q:
	K = 8691348
	goto r
a:
	return 0
s:
	ae = Fn9441(m, 40)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	b = ae
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 40
	b = s
	goto g
u:
	t = N
	goto v
z:
	P = 16
	goto A
w:
	Q = 16
	goto x
}
func Fn9897(m *base.Module, l0 int32) {
	a := m.M
	var u, i, v, w, b, e, x, y, z, A, B, j, C, k, D, E int32
	var l, g, F, n, c, f, G, H, I, J, K, o, L, N, d, h int32
	var O, P, Q, p, R, S, T, U, V, q, W, X, r, Y, s, Z int32
	var t, aa, ab int32
	_, _, _, _ = D, L, R, W
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch u - 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	case 3:
		goto k
	}
a:
	return
i:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if Y == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	t = Z - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn11804(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto a
k:
	l = *(*int32)(unsafe.Add(a, _consts[77]))
	g = *(*int32)(unsafe.Add(a, uint32(l)+68))
	F = *(*int32)(unsafe.Add(a, uint32(l)+64))
	n = 28
	c = g + F*n - n
l:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if f == 58 {
		goto e
	}
	if f == 137 {
		goto e
	}
	if f != 103 {
		goto m
	}
e:
	c = c - 28
	goto l
j:
	i = *(*int32)(unsafe.Add(a, _consts[77]))
	v = *(*int32)(unsafe.Add(a, uint32(i)+64))
	w = *(*int32)(unsafe.Add(a, uint32(i)+68))
	b = v*28 + w - 16
n:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if base.B2i32(e != 137)&base.B2i32(e != 58) == 0 {
		goto o
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	if x != 2 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y != z {
		goto d
	}
	switch e - 14 {
	case 0, 38:
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 24, 25, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto f
	case 22, 23, 26, 27:
		goto p
	default:
	}
	if 2 <= uint32(e-134) {
		goto f
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(b+15))) = uint8(A)
	B = e - 2
	*(*uint8)(unsafe.Add(a, uint32(b+12))) = uint8(B)
	return
o:
	b = b - 28
	goto n
d:
	k = 0
	D = Fn9866(m, k, 70, l0, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	return
f:
	switch e - 22 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 12, 13, 16, 17, 38, 51, 107, 108, 109, 110, 111, 138, 144:
		j = 1
		goto q
	default:
	}
	j = 0
q:
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(b+15))) = uint8(C)
	return
b:
	return
m:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c+27))))
	if G != 4 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+12)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H != I {
		goto g
	}
	if f == 184 {
		goto r
	}
	if f&252 == 204 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(c+27))) = uint8(K)
	return
g:
	if uint32(c) < uint32(g) {
		goto a
	}
	d = c
u:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d+24))))
	switch h - 98 {
	case 0, 3:
		goto v
	case 1, 2:
		goto c
	default:
	}
	if h != 155 {
		goto c
	}
v:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d+25))))
	if O != 4 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if P != Q {
		goto c
	}
	p = 0
	R = Fn9866(m, p, 70, l0, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	return
s:
	o = 0
	L = Fn9866(m, o, 70, l0, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	return
r:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(c+24))) = uint8(J)
	goto t
c:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d+27))))
	if T != 4 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(d+12)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if U != V {
		goto h
	}
	if h != 68 {
		goto a
	}
	q = 0
	W = Fn9866(m, q, 70, l0, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	return
h:
	r = d - 28
	if uint32(g) <= uint32(r) {
		d = r
		goto u
	}
	goto a
	goto a
}
func Fn9927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, O, P, b, Q, s, c, d, i, t, u, v, j, R, w, S int32
	var T, U, x, y, V, W, g, X, Y, Z, k, l, z, A, e, f int32
	var n, B, C, D, o, aa, E, ab, ac, ad, F, G, ae, af, h, ag int32
	var ah, ai, p, q, H, I, r, J, aj, ak, al, K, am, an, L int32
	var ao, ap int64
	_ = ak
	N = l1
	O = 0
	P = m.G0
	b = P - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(O)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967295
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(N)
	Q = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(s)
	if s == 1 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	z = T
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	if l3 != 0 {
		goto h
	}
i:
	if l0 != 0 {
		goto j
	}
k:
	aj = 25637908
	ak = Fn11755(m, aj, b+4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[80]))
	if K <= 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, _consts[81]))
	an = *(*int32)(unsafe.Add(a, _consts[82]))
	L = am + an*(K-1)
m:
	m.G0 = b + 32
	return L
b:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if V != 6 {
		k = y
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[83]))
	g = m.T0[W].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = g
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if Y&64 == 0 {
		k = g
		goto c
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+17)) = uint8(Z)
	k = g
c:
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+12))
	l = x + d<<4
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	z = d
	goto g
n:
	U = *(*int32)(unsafe.Add(a, uint32(c)+124))
	x = U
	goto b
f:
	c = *(*int32)(unsafe.Add(a, _consts[77]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = d + 1
	i = *(*int32)(unsafe.Add(a, _consts[79]))
	if uint32(d) < uint32(i) {
		goto n
	}
	t = i
	u = i << 4
o:
	v = u + 256
	j = t + 16
	if uint32(j) <= uint32(d) {
		t = j
		u = v
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = j
	R = *(*int32)(unsafe.Add(a, uint32(c)+124))
	w = Fn9491(m, R, v)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+124)) = w
		x = w
		goto b
	}
a:
	return 0
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(A)
	if A == 1 {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	H = ac
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	goto i
d:
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if ae != 6 {
		p = G
		goto e
	}
	af = *(*int32)(unsafe.Add(a, _consts[83]))
	h = m.T0[af].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = h
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ah&64 == 0 {
		p = h
		goto e
	}
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+17)) = uint8(ai)
	p = h
e:
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+12))
	q = F + f<<4
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	H = f
	goto q
r:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+124))
	F = ad
	goto d
p:
	e = *(*int32)(unsafe.Add(a, _consts[77]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+116))
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = f + 1
	n = *(*int32)(unsafe.Add(a, _consts[79]))
	if uint32(f) < uint32(n) {
		goto r
	}
	B = n
	C = n << 4
s:
	D = C + 256
	o = B + 16
	if uint32(o) <= uint32(f) {
		B = o
		C = D
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = o
	aa = *(*int32)(unsafe.Add(a, uint32(e)+124))
	E = Fn9491(m, aa, D)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = E
	F = E
	goto d
j:
	I = *(*int32)(unsafe.Add(a, _consts[77]))
	r = *(*int32)(unsafe.Add(a, uint32(I)+44))
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = r + 1
	J = 4
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	goto k
l:
	L = 0
	goto m
}
func Fn9939(m *base.Module, l0 int32) int32 {
	a := m.M
	var ac, c, d, n, C, D, E, o, ad, F, ae, af, G, ag, e, ah int32
	var ai, p, H, I, aj, ak, f, i, q, J, K, L, r, al, N, am int32
	var an, O, ao, P, ap, aq, s, Q, t, u, v, j, ar, R, k, w int32
	var g, b, as, S, x, y, at, au, T, U, av, aw, h, l, z, V int32
	var W, X, A, ax, Y, ay, az, Z, aA, aa, aB, aC, B, ab int32
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, _consts[77]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = d + 1
	n = *(*int32)(unsafe.Add(a, _consts[79]))
	if uint32(n) <= uint32(d) {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+124))
	G = af
d:
	ag = *(*int32)(unsafe.Add(a, _consts[83]))
	e = m.T0[ag].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = G + d<<4
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	if (ai|ac)&64 != 0 {
		goto e
	}
	H = 262
f:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = H
	I = Fn11712(m, e, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(I)+4))
	f = *(*int32)(unsafe.Add(a, _consts[77]))
	i = *(*int32)(unsafe.Add(a, uint32(f)+116))
	*(*int32)(unsafe.Add(a, uint32(f)+116)) = i + 1
	q = *(*int32)(unsafe.Add(a, _consts[79]))
	if uint32(q) <= uint32(i) {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+124))
	O = an
h:
	ao = *(*int32)(unsafe.Add(a, _consts[83]))
	P = m.T0[ao].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(P)+4))
	s = O + i<<4
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	if (aq|ak)&64 != 0 {
		goto i
	}
	Q = 262
j:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = Q
	t = e + 16
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = 0
	if u == v {
		k = v
		goto b
	}
	j = u
k:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(j+(t-1)))))
	if 92 != ar {
		goto l
	}
	k = t + j - 1
b:
	if k != 0 {
		goto m
	}
n:
	return d
c:
	C = n
	D = n << 4
o:
	E = D + 256
	o = C + 16
	if uint32(o) <= uint32(d) {
		C = o
		D = E
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = o
	ad = *(*int32)(unsafe.Add(a, uint32(c)+124))
	F = Fn9491(m, ad, E)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+124)) = F
		G = F
		goto d
	}
a:
	return 0
e:
	H = 6
	goto f
g:
	J = q
	K = q << 4
p:
	L = K + 256
	r = J + 16
	if uint32(r) <= uint32(i) {
		J = r
		K = L
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = r
	al = *(*int32)(unsafe.Add(a, uint32(f)+124))
	N = Fn9491(m, al, L)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = N
	O = N
	goto h
i:
	Q = 6
	goto j
l:
	R = j - 1
	if R != 0 {
		j = R
		goto k
	}
	k = v
	goto b
m:
	w = k + 1
	g = t + u - w
	b = Fn9490(m, g&-8+24)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	S = b + 16
	if g != 0 {
		goto q
	}
r:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(S+g))) = uint8(av)
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, _consts[77]))
	l = *(*int32)(unsafe.Add(a, uint32(h)+116))
	*(*int32)(unsafe.Add(a, uint32(h)+116)) = l + 1
	z = *(*int32)(unsafe.Add(a, _consts[79]))
	if uint32(z) <= uint32(l) {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)+124))
	Z = az
t:
	aA = *(*int32)(unsafe.Add(a, _consts[83]))
	aa = m.T0[aA].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	B = Z + l<<4
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = aa
	if (aC|aw)&64 != 0 {
		goto u
	}
	ab = 262
v:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ab
	goto n
q:
	x = w
	y = S
w:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[75]))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(au)
	T = 1
	U = x + T
	if uint32(U) < uint32(w+g) {
		x = U
		y = y + T
		goto w
	}
	goto r
s:
	V = z
	W = z << 4
x:
	X = W + 256
	A = V + 16
	if uint32(A) <= uint32(l) {
		V = A
		W = X
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = A
	ax = *(*int32)(unsafe.Add(a, uint32(h)+124))
	Y = Fn9491(m, ax, X)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+124)) = Y
	Z = Y
	goto t
u:
	ab = 6
	goto v
}
func Fn10007(m *base.Module, l0 int32) int32 {
	a := m.M
	var aG, b, c, aH, K, o, x, aI, L, aJ, aK, N, p, O, aL, g int32
	var h, P, aM, y, Q, R, aN, S, aO, T, U, V, q, W, r, X int32
	var Y, Z, aa, ab, ac, d, e, ad, ae, af, ag, ah, ai, aj, ak, aP int32
	var al, aQ, aR, i, f, aS, am, aT, z, A, an, ao, ap, s, aq, t int32
	var ar, as, aU, aV, B, C, aW, at, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var j, au, D, av, E, F, a5, aw, a6, k, G, l, n, a7, ax, a8 int32
	var ay, a9, ba, bb, bc, bd, be, bf, az, H, aA, u, I, bg, aB, v int32
	var bh, bi, bj, bk, aC, J, bl, w, aD, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, aE, bv, bw, bx, by, aF, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	aG = m.G0
	b = aG - 32
	m.G0 = b
	c = Fn11606(m, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == K {
		goto b
	}
	x = c + 32
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if aI&2 == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if L == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[84]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+L)))
	N = aK
j:
	p = *(*int32)(unsafe.Add(a, uint32(N)))
	O = p + o<<4
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aL != 1 {
		goto k
	}
	V = o & 3
	if V != 0 {
		goto l
	}
	ab = x
	ac = p
m:
	if uint32((o-1)&268435455) < 3 {
		goto b
	}
	d = ab
	e = ac
n:
	bE = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bF
	ad = 24
	bG = *(*int64)(unsafe.Add(a, uint32(e+ad)))
	*(*int64)(unsafe.Add(a, uint32(d+ad))) = bG
	ae = 16
	bH = *(*int64)(unsafe.Add(a, uint32(e+ae)))
	*(*int64)(unsafe.Add(a, uint32(d+ae))) = bH
	af = 40
	bI = *(*int64)(unsafe.Add(a, uint32(e+af)))
	*(*int64)(unsafe.Add(a, uint32(d+af))) = bI
	ag = 32
	bJ = *(*int64)(unsafe.Add(a, uint32(e+ag)))
	*(*int64)(unsafe.Add(a, uint32(d+ag))) = bJ
	ah = 48
	bK = *(*int64)(unsafe.Add(a, uint32(e+ah)))
	*(*int64)(unsafe.Add(a, uint32(d+ah))) = bK
	ai = 56
	bL = *(*int64)(unsafe.Add(a, uint32(e+ai)))
	*(*int64)(unsafe.Add(a, uint32(d+ai))) = bL
	aj = -64
	ak = e - aj
	if ak != O {
		d = d - aj
		e = ak
		goto n
	}
b:
	aP = *(*int32)(unsafe.Add(a, _consts[85]))
	if aP != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(b))) = 23161624
p:
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = *(*int32)(unsafe.Add(a, _consts[86]))
	if i != f {
		goto q
	}
	B = i
	C = f
r:
	aW = *(*int32)(unsafe.Add(a, uint32(B)+280))
	if aW != 0 {
		goto s
	}
	Fn11806(m, c+112)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = a2
	bM = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = bM
t:
	a3 = *(*int32)(unsafe.Add(a, _consts[87]))
	if a3 != l0 {
		goto u
	}
v:
	j = *(*int32)(unsafe.Add(a, _consts[88]))
	if j != 0 {
		goto w
	}
x:
	au = *(*int32)(unsafe.Add(a, _consts[89]))
	if au != 0 {
		k = au
		goto c
	}
	D = 0
	av = *(*int32)(unsafe.Add(a, _consts[85]))
	if av == D {
		k = D
		goto c
	}
	E = av
y:
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if F != 0 {
		goto z
	}
A:
	aw = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if aw != 0 {
		E = aw
		goto y
	}
	k = D
c:
	if k != 0 {
		goto B
	}
	G = 9007246
C:
	l = Fn28022(m, G)
	a = m.M
	n = Fn9490(m, l&-8+24)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	ax = n + 16
	if l != 0 {
		goto D
	}
E:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l+ax))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(ay)+280))
	if a9 != 0 {
		goto F
	}
	Fn11806(m, c+80)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bf
	bN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = bN
G:
	az = *(*int32)(unsafe.Add(a, _consts[90]))
	if az != -1 {
		w = az
		goto d
	}
	H = 0
	aA = *(*int32)(unsafe.Add(a, _consts[85]))
	if aA == H {
		w = H
		goto d
	}
	u = aA
H:
	I = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if I != 0 {
		goto I
	}
J:
	aB = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if aB != 0 {
		u = aB
		goto H
	}
	w = H
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(aD)+280))
	if bm != 0 {
		goto K
	}
	Fn11806(m, c+96)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bs
	bO = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = bO
h:
	m.G0 = b + 32
	return c
a:
	return 0
g:
	N = l0 + 32
	goto j
k:
	g = x
	h = p
L:
	P = 4
	aM = *(*int32)(unsafe.Add(a, uint32(h+P)))
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = 8
	R = *(*int32)(unsafe.Add(a, uint32(h+Q)))
	*(*int32)(unsafe.Add(a, uint32(g+Q))) = R
	*(*int32)(unsafe.Add(a, uint32(g+P))) = aM
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if R&65280 != 0 {
		goto M
	}
N:
	S = 12
	aO = *(*int32)(unsafe.Add(a, uint32(h+S)))
	*(*int32)(unsafe.Add(a, uint32(g+S))) = aO
	T = 16
	U = h + T
	if U != O {
		g = g + T
		h = U
		goto L
	}
	goto b
M:
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aN + 1
	goto N
l:
	q = x
	W = V
	r = p
O:
	bC = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(q))) = bD
	X = 16
	Y = q + X
	Z = r + X
	aa = W - 1
	if aa != 0 {
		q = Y
		W = aa
		r = Z
		goto O
	}
	ab = Y
	ac = Z
	goto m
o:
	al = 0
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	Fn9806(m, b, al, aQ<<1&2, al)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto p
q:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aS&1 != 0 {
		goto P
	}
	ap = i
Q:
	s = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aq = base.B2i32(s == f)
	if s == f {
		t = aq
		goto e
	}
	if s != 0 {
		ap = s
		goto Q
	}
	t = aq
e:
	ar = t
R:
	if ar&1 != 0 {
		goto S
	}
	as = 25640016
T:
	aU = *(*int32)(unsafe.Add(a, uint32(as)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = aV
	C = aU
	goto r
P:
	am = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if am == 0 {
		goto U
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)+288))
	z = aT
	A = am - 1
V:
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	ao = base.B2i32(an == f)
	if an == f {
		t = ao
		goto e
	}
	if A != 0 {
		z = z + 4
		A = A - 1
		goto V
	}
	t = ao
	goto e
U:
	ar = 0
	goto R
S:
	as = 25639892
	goto T
s:
	if C != 0 {
		goto W
	}
	at = B
X:
	aX = *(*int32)(unsafe.Add(a, _consts[74]))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+124))
	Fn9650(m, at, c, aY, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto t
W:
	at = C
	goto X
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bt&64 != 0 {
		goto Y
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bu + 1
	aE = 262
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE
	bv = *(*int32)(unsafe.Add(a, _consts[74]))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	Fn9990(m, c, 3, bw, b+16)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, _consts[78]))
	aF = 4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = by
	bz = *(*int32)(unsafe.Add(a, _consts[74]))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	Fn9990(m, c, aF, bA, b+16)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto h
u:
	a4 = *(*int32)(unsafe.Add(a, _consts[92]))
	if l0 != a4 {
		goto x
	}
	goto v
aa:
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+104))
	k = a6
	goto c
z:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a5 != 1 {
		goto aa
	}
	goto A
B:
	G = k + 16
	goto C
D:
	base.MemoryCopy(m, ax, G, l)
	goto E
F:
	ba = *(*int32)(unsafe.Add(a, _consts[74]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	Fn9650(m, ay, c, bb, b+16)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn11805(m, b+16)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto G
ab:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == 0 {
		goto ac
	}
	bi = *(*int32)(unsafe.Add(a, _consts[48]))
	if bi == 0 {
		goto f
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(v)+24)))
	if bj != 149 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if bk != 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, _consts[93]))
	if aC != 0 {
		J = aC
		goto i
	}
f:
	J = v
i:
	bl = *(*int32)(unsafe.Add(a, uint32(J)+20))
	w = bl
	goto d
I:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bg != 1 {
		goto ab
	}
	goto J
ac:
	bh = *(*int32)(unsafe.Add(a, uint32(I)+68))
	J = bh
	goto i
K:
	bn = *(*int32)(unsafe.Add(a, _consts[74]))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	Fn9650(m, aD, c, bo, b+16)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn11805(m, b+16)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto h
Y:
	aE = 6
	goto Z
}
func Fn10025(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, d, f, g, h, i, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e == 1 {
		c = b
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
		if f&252 != 204 {
			c = b
		} else {
			g = *(*int32)(unsafe.Add(a, _consts[94]))
			h = *(*int32)(unsafe.Add(a, uint32(d)+16))
			i = *(*int32)(unsafe.Add(a, uint32(g+h<<2)))
			c = i
		}
	}
	return c
}
func Fn10073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, t, aY, aZ, Q, R, l, a0, a1, a2, a3, e, a4, a5, S, a6 int32
	var T, U, V, W, f, X, Y, Z, u, v, aa, a7, ab, a8, ac, w int32
	var ad, x, a9, ba, b, ae, af, bb, ag, ah, ai, y, z, aj, bc, ak int32
	var bd, al, A, am, B, be, bf, bg, o, g, an, bh, ao, bi, C, D int32
	var ap, aq, ar, p, as, q, at, au, bj, av, aw, E, c, bk, bl, ax int32
	var bm, ay, bn, bo, az, aA, aB, h, aC, aD, aE, F, G, aF, bp, aG int32
	var bq, aH, H, aI, I, br, bs, d, aJ, aK, bt, aL, aM, aN, J, K int32
	var aO, bu, aP, bv, aQ, L, aR, N, bw, bx, by, n, i, bz, aS, bA int32
	var O, P, aT, aU, aV, r, aW, s, aX, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k&4194304 != 0 {
		goto r
	}
	if k&32768 != 0 {
		goto s
	}
	aw = 0
t:
	if aw != 0 {
		j = 1
		goto a
	}
	E = 0
	if k&16777216 == E {
		j = E
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bk&32 != 0 {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = *(*int32)(unsafe.Add(a, _consts[74]))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+260))
	h = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if az == h {
		goto v
	}
	d = az
	aJ = aA
w:
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+264))
	bt = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if bt != d {
		goto g
	}
	aL = 16
	aM = c + aL
	aN = aK + aL
	if aM == aN {
		goto x
	}
	if d == 0 {
		goto h
	}
	J = aM
	K = aN
	aO = d
y:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[75]))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[75]))))
	if aP == aQ {
		goto z
	}
	N = aP - aQ
i:
	if N != 0 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = bw
d:
	if n == 0 {
		j = E
		goto a
	}
	i = n
A:
	if i == l2 {
		j = 1
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if bz&1 != 0 {
		goto B
	}
	aV = l2
C:
	r = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	aW = base.B2i32(r == i)
	if r == i {
		s = aW
		goto e
	}
	if r != 0 {
		aV = r
		goto C
	}
	s = aW
e:
	aX = s
D:
	j = aX
a:
	return j
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k&524288 != 0 {
		goto E
	}
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if Q != 0 {
		goto F
	}
	av = k
G:
	return int32(uint32(av&32768)>>15) & base.B2i32(l0 == l2)
E:
	aY = Fn11180(m, l0, t, l2)
	a = m.M
	aZ = m.ExcPending
	if aZ == 0 {
		return aY
	}
b:
	return 0
F:
	R = t + 4
	l = R
H:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l+6))))
	if a0&8 != 0 {
		goto I
	}
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a4&32 != 0 {
		goto J
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, _consts[74]))
	W = *(*int32)(unsafe.Add(a, uint32(V)+260))
	f = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if U == f {
		goto K
	}
	b = U
	ae = V
L:
	af = *(*int32)(unsafe.Add(a, uint32(ae)+264))
	bb = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if b != bb {
		goto c
	}
	ag = 16
	ah = e + ag
	ai = af + ag
	if ah == ai {
		goto M
	}
	if b == 0 {
		goto j
	}
	y = ah
	z = ai
	aj = b
N:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[75]))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[75]))))
	if ak == al {
		goto O
	}
	B = ak - al
k:
	if B != 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = be
l:
	if o == 0 {
		goto m
	}
	g = o
P:
	an = 1
	if l2 == g {
		j = an
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bh&1 != 0 {
		goto Q
	}
	ar = l2
R:
	p = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	as = base.B2i32(p == g)
	if p == g {
		q = as
		goto f
	}
	if p != 0 {
		ar = p
		goto R
	}
	q = as
f:
	at = q
S:
	if at != 0 {
		j = an
		goto a
	}
m:
	au = l + 8
	if uint32(au) < uint32(R+Q<<3) {
		l = au
		goto H
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = bj
	goto G
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	a2 = Fn11180(m, l0, a1, l2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if a2 == 0 {
		goto m
	}
	return 1
c:
	bf = Fn10043(m, e, 0, 128)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	o = bf
	goto l
J:
	a5 = *(*int32)(unsafe.Add(a, _consts[95]))
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(a5) <= uint32(int32(uint32(S-1)>>2)) {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[84]))
	T = *(*int32)(unsafe.Add(a, uint32(a6+S)))
	if T != 0 {
		g = T
		goto P
	}
	goto c
K:
	X = 16
	Y = e + X
	Z = W + X
	if Y == Z {
		goto T
	}
	if f == 0 {
		goto n
	}
	u = Y
	v = Z
	aa = f
U:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[75]))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[75]))))
	if ab == ac {
		goto V
	}
	x = ab - ac
o:
	if x == 0 {
		o = l0
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[74]))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = ba
	ae = a9
	goto L
T:
	x = 0
	goto o
n:
	x = base.B2i32(uint32(f) < uint32(f)) - base.B2i32(uint32(f) < uint32(f))
	goto o
V:
	w = 1
	ad = aa - w
	if ad != 0 {
		u = u + w
		v = v + w
		aa = ad
		goto U
	}
	goto n
M:
	B = 0
	goto k
j:
	B = base.B2i32(uint32(b) < uint32(b)) - base.B2i32(uint32(b) < uint32(b))
	goto k
O:
	A = 1
	am = aj - A
	if am != 0 {
		y = y + A
		z = z + A
		aj = am
		goto N
	}
	goto j
Q:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+272))
	if ao == 0 {
		goto W
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+288))
	C = bi
	D = ao - 1
X:
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	aq = base.B2i32(ap == g)
	if ap == g {
		q = aq
		goto f
	}
	if D != 0 {
		C = C + 4
		D = D - 1
		goto X
	}
	q = aq
	goto f
W:
	at = 0
	goto S
s:
	aw = base.B2i32(l0 == l2)
	goto t
u:
	bl = *(*int32)(unsafe.Add(a, _consts[95]))
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(int32(uint32(ax-1)>>2)) < uint32(bl) {
		goto Y
	}
Z:
	bn = Fn10043(m, c, 0, 128)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	n = bn
	goto d
Y:
	bm = *(*int32)(unsafe.Add(a, _consts[84]))
	ay = *(*int32)(unsafe.Add(a, uint32(bm+ax)))
	if ay != 0 {
		i = ay
		goto A
	}
	goto Z
g:
	bx = Fn10043(m, c, 0, 128)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	n = bx
	goto d
v:
	aC = 16
	aD = c + aC
	aE = aB + aC
	if aD == aE {
		goto aa
	}
	if h == 0 {
		goto p
	}
	F = aD
	G = aE
	aF = h
ab:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[75]))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[75]))))
	if aG == aH {
		goto ac
	}
	I = aG - aH
q:
	if I == 0 {
		n = l0
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = *(*int32)(unsafe.Add(a, _consts[74]))
	d = br
	aJ = bs
	goto w
aa:
	I = 0
	goto q
p:
	I = base.B2i32(uint32(h) < uint32(h)) - base.B2i32(uint32(h) < uint32(h))
	goto q
ac:
	H = 1
	aI = aF - H
	if aI != 0 {
		F = F + H
		G = G + H
		aF = aI
		goto ab
	}
	goto p
x:
	N = 0
	goto i
h:
	N = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto i
z:
	L = 1
	aR = aO - L
	if aR != 0 {
		J = J + L
		K = K + L
		aO = aR
		goto y
	}
	goto h
B:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+272))
	if aS == 0 {
		goto ad
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+288))
	O = bA
	P = aS - 1
ae:
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	aU = base.B2i32(aT == i)
	if aT == i {
		s = aU
		goto e
	}
	if P != 0 {
		O = O + 4
		P = P - 1
		goto ae
	}
	s = aU
	goto e
ad:
	aX = 0
	goto D
}
func Fn10121(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, y, U, f, j, V, k, W, g, z, X, l, Y, A, Z, n int32
	var b, aa, B, o, ab, C, ac, d, D, ad, E, ae, af, ag, c, ah int32
	var p, q, F, ai, aj, ak, r, al, G, s, t, am, H, u, an, I int32
	var v, ao, J, ap, aq, e, K, ar, h, as, at, L, au, N, w, O int32
	var i, av, aw, P, ax, Q, ay, R, S, T, az int32
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = *(*int32)(unsafe.Add(a, uint32(y)+88))
	if U == x {
		goto e
	}
	f = y
	j = x
i:
	V = *(*int32)(unsafe.Add(a, uint32(f)+96))
	k = V + j*12
	W = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(l1) < uint32(W) {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(g) <= uint32(l1) {
		goto a
	}
	if base.B2i32(l2 != 0)&base.B2i32(uint32(l2) < uint32(g)) != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if l2 == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+68))
	l = X + g*28
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if Y&1 == 0 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if base.B2i32(A != 127)&base.B2i32(A != 70) != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(l2) < uint32(Z+g) {
		goto a
	}
c:
	n = z & -8
	b = l0 + n
	switch z & 7 {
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
a:
	S = j + 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	az = *(*int32)(unsafe.Add(a, uint32(T)+88))
	if uint32(S) < uint32(az) {
		f = T
		j = S
		goto i
	}
e:
	return
l:
	ay = *(*int32)(unsafe.Add(a, _consts[96]))
	if ay&-4438 != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if R&-4438 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = R
	goto a
m:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+68))
	e = aq + l1*28
o:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e+24))))
	if K&254 == 54 {
		goto p
	}
q:
	e = e - 28
	goto o
k:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ag == 7 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == -1 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, _consts[97]))
	p = ah + c*12
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 4294967293 < uint32(q-1) {
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q)+10)))
	if F == 255 {
		goto f
	}
	ai = F - 1
	*(*uint8)(unsafe.Add(a, uint32(q)+10)) = uint8(ai)
f:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if c != aj {
		goto r
	}
s:
	ak = *(*int32)(unsafe.Add(a, _consts[98]))
	if ak-1 == c {
		goto t
	}
d:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	if an<<8 == I {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	J = ao - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = J
	if J != 0 {
		goto a
	}
	Fn11804(m, v)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto a
n:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D | 256
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	E = ad - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E == 0 {
		goto u
	}
	if D&-1008 != 0 {
		goto a
	}
	Fn11215(m, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
j:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	if aa<<8 == B {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	C = ab - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto a
	}
	Fn11804(m, o)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		goto a
	}
b:
	return
u:
	Fn11600(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
r:
	Fn11284(m, c)
	a = m.M
	goto s
t:
	r = 0
	if c == r {
		u = r
		goto g
	}
	al = *(*int32)(unsafe.Add(a, _consts[97]))
	G = 12
	s = c
	t = al + c*G - G
v:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if am != 0 {
		goto w
	}
	H = s - 1
	if H != 0 {
		s = H
		t = t - 12
		goto v
	}
	u = r
g:
	*(*int32)(unsafe.Add(a, _consts[98])) = u
	goto d
w:
	u = s
	goto g
x:
	if K == 54 {
		goto y
	}
	N = *(*int32)(unsafe.Add(a, uint32(e+16)))
	w = l0 + (n + N<<2)
	O = N + 1
z:
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if av&64 != 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	P = aw - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto h
	}
	Fn9443(m, i)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
h:
	Q = O - 1
	if Q != 0 {
		w = w - 4
		O = Q
		goto z
	}
	goto a
p:
	ar = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ar == n {
		goto x
	}
	goto q
y:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if as&64 != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	L = at - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto a
	}
	Fn9443(m, h)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10327(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, N, O, P, f, o, p, Q, d, q, r, s, R, t, u, S int32
	var g, T, U, h, V, W, i, X, v, Y, w, Z, aa, ab, ac, ad int32
	var ae, af, b, x, ag, ah, y, ai, aj, ak, z, al, am, c, A, B int32
	var C, an, j, D, ao, e, ap, E, aq, ar, k, as, F, at, G, au int32
	var av, aw, l, ax, H, ay, I, az, aA, aB, n, aC, J, aD, K, aE int32
	var aF, aG, aH int32
	var aI int64
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + P
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if o == 12 {
		goto m
	}
	d = f
	q = o
n:
	r = q & 255
	if r != 8 {
		goto o
	}
	t = d
p:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if T == 6 {
		goto q
	}
	h = Fn11650(m, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if h != 0 {
		b = h
		x = h
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if X == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Y - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11804(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
f:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab&6 == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ac)+8)) = 0
b:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ax == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ay - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11804(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if aC == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	aD = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aD - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11804(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
h:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = m.G0
	m.G0 = aH + 32
	return aG + 56
l:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if as == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	G = at - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11804(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A&65280 == 0 {
		e = c
		goto j
	}
	if A&255 == 10 {
		goto r
	}
	j = c
s:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ao + 1
	e = j
j:
	aI = *(*int64)(unsafe.Add(a, uint32(e)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = l0 + ap
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(E))) = aI
	goto c
e:
	ag = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	y = m.T0[ah].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, x, l0+O, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aj&64 != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	z = ak - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		goto d
	}
	Fn9443(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if am == 0 {
		goto c
	}
	if y == 0 {
		goto c
	}
	c = y
	goto i
k:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10322(m, d, l0+ad, l1, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if af == 0 {
		goto c
	}
	c = 25638056
	goto i
m:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	d = p
	q = Q
	goto n
o:
	if r != 10 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if R != 8 {
		goto k
	}
	t = s + 8
	goto p
q:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	b = 0
	x = U
	goto e
a:
	return 0
r:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = B + 8
	an = int32(*(*uint8)(unsafe.Add(a, uint32(B)+17)))
	if an == 0 {
		e = C
		goto j
	}
	j = C
	goto s
}
func Fn10372(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, F, G, H, h, I, J, d, f, s, t, u, K, L, b, v int32
	var w, N, x, i, y, O, P, j, Q, R, g, S, T, U, V, k int32
	var z, W, X, c, l, Y, Z, aa, ab, ac, ad, e, ae, n, af, ag int32
	var o, A, ah, ai, aj, ak, al, p, am, B, an, C, ao, ap, aq, q int32
	var ar, D, as, E, at, au, av, aw int32
	_ = ac
	r = 0
	F = m.G0
	m.G0 = F - 32
	G = m.G0
	if G < r {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if I == 12 {
		goto j
	}
	d = h
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if t&6 != 0 {
		goto l
	}
	switch t - 1 {
	case 0:
		goto m
	default:
		b = r
	case 7:
		goto n
	}
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v != 8 {
		goto o
	}
	x = d
p:
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	j = O + P
	Q = *(*int32)(unsafe.Add(a, uint32(i)+20))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	g = m.T0[R].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, y, 2, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if g != 0 {
		goto q
	}
	Fn10374(m, i, y, j, b, l1, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ak&6 == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if am == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	C = an - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn11804(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
d:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ar == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	E = as - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn11804(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
e:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = m.G0
	m.G0 = aw + 32
	return av + 56
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	d = J
	goto k
l:
	b = l0 + f
	goto c
n:
	u = l0 + f
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if K != 0 {
		b = u
		goto c
	}
	Fn10105(m, f, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	b = 25638056
	goto c
m:
	b = f
	goto c
a:
	return 0
f:
	Fn10322(m, d, s, l1, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
o:
	if v != 10 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if N != 8 {
		goto f
	}
	x = w + 8
	goto p
q:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch T - 10 {
	case 0:
		goto r
	default:
		c = g
	case 5:
		goto s
	}
t:
	l = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if l == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if Y&33554431 == 0 {
		goto g
	}
	Fn10373(m, l, c, b, l1, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = c
h:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + ag
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if A&65280 == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	goto b
r:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	z = k + 8
	W = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if W == 0 {
		c = z
		goto t
	}
	Fn10354(m, k, b, l1, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = z
	goto h
s:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V)+8)) = 1
	goto b
g:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[99])))
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, c, c, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = c
	goto h
}
func Fn10512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, N, O, P, r, s, Q, R, k, S, T, U, V, W, t, X int32
	var d, Y, Z, aa, u, ab, ac, b, ad, h, ae, af, ag, ah, l, ai int32
	var c, f, aj, v, w, n, ak, al, x, y, am, an, ao, ap, z, A int32
	var o, aq, B, C, i, D, ar, E, F, G, H, I, p, as, q, at int32
	var au, e, J, K, av, j, aw, g, ax int32
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(O+P)))
	if r == 0 {
		goto e
	}
	t = r
f:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + X
	Y = Fn9574(m, d, t)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+64))
	b = m.T0[ac].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if w == 2 {
		goto i
	}
	z = w
j:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	B = o + aq + 3
	if z&255 == 1 {
		G = o
		H = A
		I = B
		goto k
	}
	C = B
	i = o
	D = A
l:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(E) < uint32(i) {
		goto m
	}
	F = i
n:
	G = i
	H = D
	I = ar + C - F
k:
	p = I << 4
	as = *(*int32)(unsafe.Add(a, _consts[100]))
	q = *(*int32)(unsafe.Add(a, _consts[101]))
	if uint32(as-q) < uint32(p) {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = q + p
	e = q
	J = 2097928
p:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = av + 1
	j = e
c:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	g = l1 + 28
b:
	ax = m.G0
	m.G0 = ax + 32
	return g
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	R = *(*int32)(unsafe.Add(a, uint32(s)+16))
	k = Fn10055(m, Q, R, 512)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if k == 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(V+W))) = k
	t = k
	goto f
a:
	return 0
q:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = U
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aa
	goto b
h:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h != 0 {
		goto r
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	if ae == 60 {
		af = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = af + 56
		goto b
	}
r:
	ag = *(*int32)(unsafe.Add(a, _consts[48]))
	if ag != 0 {
		goto s
	}
	l = h<<4 + 48
	ai = *(*int32)(unsafe.Add(a, _consts[100]))
	c = *(*int32)(unsafe.Add(a, _consts[101]))
	if uint32(ai-c) < uint32(l) {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = c + l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 23145312
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	j = c
	goto c
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ah
	goto b
t:
	f = Fn10060(m, l)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 262144
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 23145312
	j = f
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if n&1 != 0 {
		goto u
	}
	x = n
v:
	if x != 0 {
		goto w
	}
	Fn10117(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	z = ap
	goto j
u:
	ak = *(*int32)(unsafe.Add(a, _consts[84]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+n)))
	x = al
	goto v
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = *(*int32)(unsafe.Add(a, uint32(b)+44))
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	C = y + am + 3
	i = y
	D = an
	goto l
m:
	F = E
	goto n
o:
	at = Fn10060(m, p)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	e = at
	J = 2360072
	goto p
}
func Fn10523(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, f, c, T, x, U, V, d, y, g, o, l, W, p, q, j int32
	var z, r, A, s, B, t, C, D, E, u, X, F, v, G, H, n int32
	var Y, h, Z, aa, ab, ac, ad, ae, I, af, J, ag, ah, ai, aj, ak int32
	var al, i, am, an, K, ao, ap, aq, ar, as, k, at, au, av, aw, ax int32
	var ay, L, az, N, aA, aB, e, O, aC, aD, aE, aF, aG, P int32
	var b, Q, w, R float64
	_, _ = av, aE
	S = m.G0
	f = S - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if T != 0 {
		goto h
	}
i:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + V
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if y != 6 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < o {
		k = g
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if o <= 47 {
		goto l
	}
m:
	p = g + 16
	q = f + 12
	j = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	r = base.B2i32(z == 45)
	A = p + r
	s = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if base.B2i32(s == 48)&base.B2i32(2 <= uint32(l)) != 0 {
		h = j
		goto d
	}
	B = l - r
	if 10 < B {
		h = j
		goto d
	}
	if base.B2i32(B == 10)&base.B2i32(51 <= s) != 0 {
		h = j
		goto d
	}
	t = s - 48
	*(*int32)(unsafe.Add(a, uint32(q))) = t
	if z == 45 {
		goto n
	}
	C = 1
o:
	if l != C {
		goto p
	}
	n = t
q:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Y == 45 {
		goto r
	}
	if n < 0 {
		h = j
		goto d
	}
s:
	h = 1
d:
	if h == 0 {
		k = g
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	O = Z
t:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(l0+aC)))
	aE = Fn11310(m, aD, O, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
e:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = aG + 28
u:
	m.G0 = f + 16
	return P
h:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = U + 1
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	O = e
	goto t
v:
	Fn10548(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ay == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	N = az - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11804(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto e
c:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l0+at)))
	av = Fn11293(m, au, k, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto e
w:
	Fn10101(m, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[63]))
	k = as
	goto c
x:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	Fn11872(m, 2, 9243495, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	e = aq
	goto b
y:
	e = 1
	goto b
z:
	e = 0
	goto b
A:
	b = *(*float64)(unsafe.Add(a, uint32(d)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(b)<<1) {
		goto B
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto C
	}
	i = base.I32_trunc_sat_f64_s(b)
f:
	if base.F64_lt(b, float64(-2.147483648e+09)) != 0 {
		e = i
		goto b
	}
	if base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		e = i
		goto b
	}
	if base.F64_eq(b, base.F64_convert_i32_s(i)) != 0 {
		e = i
		goto b
	}
	Fn11652(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	e = i
	goto b
D:
	Fn11872(m, 8192, 8941596, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[48]))
	if ad != 0 {
		goto E
	}
	aj = *(*int32)(unsafe.Add(a, _consts[63]))
	k = aj
	goto c
F:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	d = ab + 8
	goto j
G:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	e = aa
	goto b
k:
	switch y {
	case 0:
		goto w
	case 1:
		goto D
	case 2:
		goto z
	case 3:
		goto y
	case 4:
		goto G
	case 5:
		goto A
	default:
		goto v
	case 9:
		goto x
	case 10:
		goto F
	}
l:
	if o != 45 {
		k = g
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((W-58)&255) < 246 {
		k = g
		goto c
	}
	goto m
n:
	C = 2
	goto o
p:
	D = r ^ -1 + l
	E = t
	u = A + 1
H:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	F = (X - 48) & 255
	if 9 < uint32(F) {
		h = j
		goto d
	}
	v = E*10 + F
	*(*int32)(unsafe.Add(a, uint32(q))) = v
	G = 1
	H = D - G
	if H != 0 {
		D = H
		E = v
		u = u + G
		goto H
	}
	n = v
	goto q
r:
	if n-1 < 0 {
		h = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0 - n
	goto s
a:
	return 0
E:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ae == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	J = af - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11804(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
g:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = ai
	goto u
B:
	Fn11653(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	i = 0
	goto f
C:
	Fn11653(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Q = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), Q)), b)
	if base.F64_lt(w, float64(0)) != 0 {
		goto I
	}
	R = w
J:
	i = base.I32_trunc_sat_f64_u(R)
	goto f
I:
	R = base.F64_add(base.F64_ceil(w), Q)
	goto J
}
func Fn10581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, d, ag, b, ah, ai, aj, ak, al, g, l, H, am, I, n, J int32
	var i, j, an, K, ao, ap, L, o, N, p, e, aq, q, r, ar, O int32
	var s, t, u, P, Q, R, v, S, w, x, as, T, at, au, av, aw int32
	var ax, f, ay, az, y, z, aA, U, A, B, C, V, W, X, D, Y int32
	var E, F, aB, Z, aC, aD, aE, aF, c, aa, ab, ac, aG, G, ad, aH int32
	var k, aI, ae, aJ, h, aK, aL, aM, aN int32
	var aO int64
	_ = aj
	af = m.G0
	d = af - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ah&10 != 0 {
		goto l
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if ai&16 == 0 {
		goto m
	}
n:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = al
o:
	l = *(*int32)(unsafe.Add(a, uint32(g)+16))
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l+(H|am)<<2)))
	if I == -1 {
		goto p
	}
	n = I + l
	J = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if J == b {
		p = n
		goto f
	}
	i = n
	j = J
q:
	an = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if an != H {
		goto e
	}
	if j == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if K != ao {
		goto e
	}
	ap = Fn28009(m, j+16, b+16, K)
	a = m.M
	if ap == 0 {
		p = i
		goto f
	}
e:
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if L == -1 {
		goto r
	}
	o = L + l
	N = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if N != b {
		i = o
		j = N
		goto q
	}
	p = o
f:
	e = p
g:
	if e == 0 {
		goto s
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ax != 12 {
		c = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ay != 0 {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, _consts[74]))
	y = *(*int32)(unsafe.Add(a, uint32(az)+88))
	if b == y {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if z == aA {
		goto u
	}
v:
	F = 25638056
	switch l2 - 1 {
	case 0:
		goto w
	default:
	case 2, 4:
		c = F
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	if aB&2 != 0 {
		goto x
	}
	Z = 9357320
y:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Z
	Fn11872(m, 2, 9033872, d+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if l2 != 2 {
		c = F
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, _consts[48]))
	if aD != 0 {
		c = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	h = f
d:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aK))) = h
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aL)+8)) = 12
h:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 32
	return aN + 28
c:
	Fn11185(m, l2, l1, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	goto h
a:
	switch l2 {
	case 0, 3:
		goto z
	default:
		h = c
		goto d
	}
A:
	aE = Fn11292(m, g, b, 25638056)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	h = aE
	goto d
l:
	g = 25638224
	goto o
m:
	aj = Fn10057(m)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		goto n
	}
b:
	return 0
p:
	e = 0
	goto g
r:
	e = 0
	goto g
s:
	aq = *(*int32)(unsafe.Add(a, _consts[74]))
	q = *(*int32)(unsafe.Add(a, uint32(aq)+88))
	if b == q {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == ar {
		goto B
	}
C:
	x = 25638056
	switch l2 - 1 {
	case 0:
		goto A
	default:
	case 2, 4:
		c = x
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	if as&2 != 0 {
		goto D
	}
	T = 9357320
E:
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	Fn11872(m, 2, 9033872, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if l2 != 2 {
		c = x
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[48]))
	if au != 0 {
		c = x
		goto a
	}
	av = Fn11293(m, g, b, 25638056)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	h = av
	goto d
B:
	O = 16
	s = 0
	if r == s {
		w = s
		goto i
	}
	t = b + O
	u = q + O
	P = r
F:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if Q == R {
		goto G
	}
	w = Q - R
i:
	if w == 0 {
		goto c
	}
	goto C
G:
	v = 1
	S = P - v
	if S != 0 {
		t = t + v
		u = u + v
		P = S
		goto F
	}
	w = s
	goto i
D:
	T = 9293730
	goto E
t:
	c = f
	goto a
u:
	U = 16
	A = 0
	if z == A {
		E = A
		goto j
	}
	B = b + U
	C = y + U
	V = z
H:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if W == X {
		goto I
	}
	E = W - X
j:
	if E == 0 {
		goto c
	}
	goto v
I:
	D = 1
	Y = V - D
	if Y != 0 {
		B = B + D
		C = C + D
		V = Y
		goto H
	}
	E = A
	goto j
w:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	h = f
	goto d
x:
	Z = 9293730
	goto y
z:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aa&65280 == 0 {
		k = c
		goto k
	}
	if aa&255 == 10 {
		goto J
	}
	G = c
K:
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	aH = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aH + 1
	k = G
k:
	aO = *(*int64)(unsafe.Add(a, uint32(k)))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = l0 + aI
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(ae))) = aO
	goto h
J:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = ab + 8
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+17)))
	if aG == 0 {
		k = ac
		goto k
	}
	G = ac
	goto K
}
func Fn10722(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, c, H, i, s, t, I, j, u, J, K, b, v, w, L, x int32
	var g, k, N, O, y, P, d, l, Q, R, n, S, T, U, e, V int32
	var W, h, X, Y, Z, aa, ab, z, ac, ad, A, ae, af, o, ag, B int32
	var ah, C, ai, aj, ak, D, al, p, am, E, an, f, ao, q, r, ap int32
	var F, aq, ar, as int32
	var at int64
	G = m.G0
	c = G - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + H
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if s == 12 {
		goto h
	}
	j = i
	u = s
i:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	b = l0 + K
	v = u & 255
	if v != 8 {
		goto j
	}
	x = j
k:
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	k = l0 + J
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if N == 6 {
		goto l
	}
	y = Fn11655(m, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = y
	l = y
m:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	n = m.T0[R].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, l, 5, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if n == 0 {
		goto n
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	switch ab {
	case 0:
		goto o
	default:
		z = n
	case 15:
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = z
b:
	if d == 0 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ac&64 != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	A = ad - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto c
	}
	Fn9443(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if ag == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ah - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11804(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if al == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(D)))
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	E = am - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	if E != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ao != 12 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+4))
	F = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if F&65280 == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aq + 1
f:
	Fn11804(m, p)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
e:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return as + 28
h:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	j = t
	u = I
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto c
j:
	if v != 10 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if L != 8 {
		goto g
	}
	x = w + 8
	goto k
l:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	d = 0
	l = O
	goto m
a:
	return 0
n:
	T = *(*int32)(unsafe.Add(a, uint32(g)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T)+20))
	e = m.T0[U].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, l, 5, c, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if b == e {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, _consts[48]))
	if aa == 0 {
		z = e
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto b
r:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if W != 10 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if X != 1 {
		goto b
	}
	at = *(*int64)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(e))) = at
	Fn9486(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto b
}
func Fn11380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aL, b, j, P, Q, k, c, l, aM, aN, aO, d, R, aP, S, n int32
	var o, T, aQ, U, aR, V, p, W, q, r, X, Y, Z, aa, ab, aS int32
	var ac, ad, s, t, ae, aT, af, aU, ag, u, ah, v, aV, aW, f, aX int32
	var aY, aZ, a0, a1, ai, a2, aj, ak, al, a3, a4, w, x, a5, am, y int32
	var an, h, i, a6, ao, a7, a8, ap, z, aq, A, B, a9, C, D, ar int32
	var as, E, F, g, ba, bb, bc, bd, e, at, be, au, G, H, av, bf int32
	var aw, bg, ax, I, ay, J, az, aA, aB, aC, aD, bh, bi, aE, bj, aF int32
	var aG, K, L, aH, bk, aI, bl, aJ, N, aK, O, bm, bn, bo int32
	_ = a3
	aL = m.G0
	b = aL - 160
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l2)+296))
	if j == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if P == 0 {
		goto g
	}
	Q = l0 + 16
	k = j + 4
	c = P
	l = l4
r:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aM == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if aN != aO {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if d != aP {
		goto a
	}
	S = R + 16
	if S == Q {
		goto s
	}
	if d == 0 {
		goto h
	}
	n = S
	o = Q
	T = d
t:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[75]))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[75]))))
	if U == V {
		goto u
	}
	q = U - V
i:
	if q != 0 {
		goto a
	}
	base.MemoryCopy(m, b+4, l1, int32(156))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if X&7 != 0 {
		goto v
	}
	Y = r
w:
	Z = Y | X
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	if r&32 != 0 {
		goto d
	}
	aa = 36
	if Z&aa != aa {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if aS == 11 {
		goto x
	}
y:
	Fn11872(m, 128, 8544030, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
d:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = Fn11712(m, aW, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn11395(m, l2, aY, f, b+4)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a0&64 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
a:
	aj = 4
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if ak != 0 {
		k = k + aj
		c = ak
		l = l + aj
		goto r
	}
g:
	if l3 != 0 {
		goto z
	}
A:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if a9 == 2 {
		goto B
	}
	C = 92
C:
	if C != 0 {
		goto D
	}
E:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+296))
	if D == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	if ar == 0 {
		goto j
	}
	as = l0 + 16
	E = l4
	F = D + 4
	g = ar
F:
	ba = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ba != 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bb == 0 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if bc != bd {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	be = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if e != be {
		goto c
	}
	au = at + 16
	if au == as {
		goto G
	}
	if e == 0 {
		goto k
	}
	G = au
	H = as
	av = e
H:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[75]))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[75]))))
	if aw == ax {
		goto I
	}
	J = aw - ax
l:
	if J != 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aA&7 != 0 {
		goto J
	}
	aB = az
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB | aA
c:
	aC = 4
	aD = *(*int32)(unsafe.Add(a, uint32(F)))
	if aD != 0 {
		E = E + aC
		F = F + aC
		g = aD
		goto F
	}
j:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bh&32 != 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aE = 36
	if bi&aE != aE {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bj == 11 {
		goto L
	}
M:
	Fn11872(m, 128, 8544030, 0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
e:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn11395(m, l2, bn, l0, b+4)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
N:
	m.G0 = b + 160
	return
s:
	q = 0
	goto i
h:
	q = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto i
u:
	p = 1
	W = T - p
	if W != 0 {
		n = n + p
		o = o + p
		T = W
		goto t
	}
	goto h
v:
	Y = r & -8
	goto w
x:
	ac = ab + 16
	ad = 8487986
	if ac == ad {
		goto O
	}
	s = ac
	t = ad
	ae = 11
P:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[75]))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[75]))))
	if af == ag {
		goto Q
	}
	v = af - ag
m:
	if v == 0 {
		goto d
	}
	goto y
O:
	v = 0
	goto m
R:
	v = 0
	goto m
Q:
	u = 1
	ah = ae - u
	if ah != 0 {
		s = s + u
		t = t + u
		ae = ah
		goto P
	}
	goto R
b:
	return
z:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if al == 0 {
		goto S
	}
	w = al
T:
	x = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	am = *(*int32)(unsafe.Add(a, uint32(x+(a5|w)<<2)))
	if am == -1 {
		goto U
	}
	y = am + x
	an = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if an == l0 {
		A = y
		goto n
	}
	h = y
	i = an
V:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if a6 != w {
		goto f
	}
	if i == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ao != a7 {
		goto f
	}
	a8 = Fn28009(m, i+16, l0+16, ao)
	a = m.M
	if a8 == 0 {
		A = h
		goto n
	}
f:
	ap = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ap == -1 {
		goto W
	}
	z = ap + x
	aq = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if aq != l0 {
		h = z
		i = aq
		goto V
	}
	A = z
n:
	B = A
o:
	if B != 0 {
		goto N
	}
	goto A
S:
	a3 = Fn11774(m, l0)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = a4
	goto T
U:
	B = 0
	goto o
W:
	B = 0
	goto o
B:
	C = 156
	goto C
D:
	base.MemoryCopy(m, b+4, l1, C)
	goto E
G:
	J = 0
	goto l
k:
	J = base.B2i32(uint32(e) < uint32(e)) - base.B2i32(uint32(e) < uint32(e))
	goto l
I:
	I = 1
	ay = av - I
	if ay != 0 {
		G = G + I
		H = H + I
		av = ay
		goto H
	}
	goto k
J:
	aB = az & -8
	goto K
L:
	aF = l0 + 16
	aG = 8487986
	if aF == aG {
		goto X
	}
	K = aF
	L = aG
	aH = 11
Y:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[75]))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[75]))))
	if aI == aJ {
		goto Z
	}
	O = aI - aJ
p:
	if O == 0 {
		goto e
	}
	goto M
X:
	O = 0
	goto p
q:
	O = 0
	goto p
Z:
	N = 1
	aK = aH - N
	if aK != 0 {
		K = K + N
		L = L + N
		aH = aK
		goto Y
	}
	goto q
	goto q
}
func Fn11779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, F, b, G, H, al, am, an, ao, ap, aq, ar, as, e, I, J int32
	var K, h, L, c, d, at, i, N, au, j, O, av, k, P, aw, l int32
	var Q, ax, n, R, ay, S, T, az, o, g, U, aA, V, W, p, aB int32
	var q, aC, r, s, t, X, Y, Z, u, aa, v, ab, ac, aD, ad, ae int32
	var w, aE, x, aF, y, z, A, af, ag, ah, B, ai, C, aj, aG, aH int32
	var aI, aJ, aK, f, ak, aL, D int32
	E = 5381
	if 8 <= uint32(l1) {
		goto l
	}
	L = l1
	c = l0
	d = E
m:
	switch L - 1 {
	case 0:
		S = c
		T = d
		goto a
	case 1:
		n = c
		R = d
		goto b
	case 2:
		l = c
		Q = d
		goto c
	case 3:
		k = c
		P = d
		goto d
	case 4:
		j = c
		O = d
		goto e
	case 5:
		i = c
		N = d
		goto f
	case 6:
		goto n
	default:
		o = d
	}
o:
	g = o | -2147483648
	U = *(*int32)(unsafe.Add(a, _consts[102]))
	aA = *(*int32)(unsafe.Add(a, _consts[103]))
	V = *(*int32)(unsafe.Add(a, uint32(U+(o|aA)<<2)))
	if V != -1 {
		goto p
	}
q:
	ac = *(*int32)(unsafe.Add(a, _consts[104]))
	aD = *(*int32)(unsafe.Add(a, _consts[105]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+(aD|g)<<2)))
	if ad != -1 {
		goto r
	}
s:
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if aG == 1 {
		goto t
	}
	aJ = Fn9493(m, l1, 1, 24)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto u
	}
	f = aJ
v:
	if f == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	ak = f + 16
	if l1 != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+ak))) = uint8(aL)
	D = f
g:
	return D
l:
	F = l1
	b = l0
	G = E
z:
	H = 7
	al = int32(*(*int8)(unsafe.Add(a, uint32(b+H))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(b+6))))
	an = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(b+4))))
	ap = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	as = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	e = 33
	I = al + (am+(an+(ao+(ap+(aq+(ar+(as+G*e)*e)*e)*e)*e)*e)*e)*e
	J = 8
	K = b + J
	h = F - J
	if uint32(H) < uint32(h) {
		F = h
		b = K
		G = I
		goto z
	}
	L = h
	c = K
	d = I
	goto m
a:
	az = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	o = az + T*33
	goto o
b:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	S = n + 1
	T = ay + R*33
	goto a
c:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	R = ax + Q*33
	goto b
d:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = k + 1
	Q = aw + P*33
	goto c
e:
	av = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	k = j + 1
	P = av + O*33
	goto d
f:
	au = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	j = i + 1
	O = au + N*33
	goto e
n:
	at = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	i = c + 1
	N = at + d*33
	goto f
p:
	W = V
A:
	p = W + U
	aB = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aB != g {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aC != l1 {
		goto h
	}
	r = 0
	if l1 == r {
		v = r
		goto i
	}
	s = q + 16
	t = l0
	X = l1
B:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if Y == Z {
		goto C
	}
	v = Y - Z
i:
	if v == 0 {
		D = q
		goto g
	}
h:
	ab = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ab != -1 {
		W = ab
		goto A
	}
	goto q
C:
	u = 1
	aa = X - u
	if aa != 0 {
		s = s + u
		t = t + u
		X = aa
		goto B
	}
	v = r
	goto i
r:
	ae = ad
D:
	w = ae + ac
	aE = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if aE != g {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aF != l1 {
		goto j
	}
	y = 0
	if l1 == y {
		C = y
		goto k
	}
	z = x + 16
	A = l0
	af = l1
E:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ag == ah {
		goto F
	}
	C = ag - ah
k:
	if C == 0 {
		D = x
		goto g
	}
j:
	aj = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aj != -1 {
		ae = aj
		goto D
	}
	goto s
F:
	B = 1
	ai = af - B
	if ai != 0 {
		z = z + B
		A = A + B
		af = ai
		goto E
	}
	C = y
	goto k
t:
	aH = Fn9504(m, l1, 1, 24)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		f = aH
		goto v
	}
u:
	return 0
w:
	return 0
x:
	base.MemoryCopy(m, ak, l0, l1)
	goto y
}
func Fn12044(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, G, k, l, n, H, b, h, I, J, o, K, L, p, f, N int32
	var c, O, q, g, P, r, Q, j, s, t, u, v, R, w, i, x int32
	var y, S int32
	var d, T, U, V, W, z, e, A, B, C, D, E, X, Y, Z int64
	F = base.B2i32(l0 < 0)
	if l0 < 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[110]))
	if G <= l0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, _consts[111]))
	if k == 0 {
		goto h
	}
	l = k + l0*20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 <= n {
		b = n
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if H != 1 {
		b = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 8
	return -1
a:
	h = 0
	if b < h {
		f = h
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[107]))
	if I <= b {
		f = h
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[108]))
	o = J + b*12
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if K != 1 {
		f = h
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if L != 0 {
		goto i
	}
	p = 1
j:
	f = p
b:
	if f == 0 {
		goto k
	}
	base.MemoryFill(m, l1, int32(0), int32(144))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 4096
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = 1
	if f == 2 {
		goto l
	}
	w = 49536
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = w
c:
	return 0
e:
	if F == 0 {
		b = l0
		goto a
	}
	return -1
h:
	b = l0
	goto a
d:
	if s <= i {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[111]))
	if x == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(x+i*20)+12))
	if y == 0 {
		goto c
	}
	Fn12072(m, y, l1, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto n
	}
	return 0
f:
	i = b
	goto d
i:
	p = 2
	goto j
k:
	N = m.G0
	c = N + -64
	m.G0 = c
	O = m.Wasi_snapshot_preview1.Fd_filestat_get(m, b, c)
	a = m.M
	q = O & 65535
	if q != 0 {
		goto o
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = d
	T = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = V
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = d
	W = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = W
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = d
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = g
	z = *(*int64)(unsafe.Add(a, uint32(c)+56))
	e = 1000000000
	A = base.I64_div_u_s(z, e)
	*(*int64)(unsafe.Add(a, uint32(l1)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(c)+48))
	C = base.I64_div_u_s(B, e)
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(c)+40))
	E = base.I64_div_u_s(D, e)
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = E
	X = D - E*e
	*(*uint32)(unsafe.Add(a, uint32(l1)+80)) = uint32(X)
	Y = B - C*e
	*(*uint32)(unsafe.Add(a, uint32(l1)+96)) = uint32(Y)
	Z = z - A*e
	*(*uint32)(unsafe.Add(a, uint32(l1)+112)) = uint32(Z)
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = g
	*(*int64)(unsafe.Add(a, uint32(l1)+132)) = d
	*(*int64)(unsafe.Add(a, uint32(l1)+124)) = d
	*(*int64)(unsafe.Add(a, uint32(l1)+116)) = d
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	r = (P - 2) & 255
	if 5 < uint32(r) {
		j = g
		goto g
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[109]))))
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = Q
	j = g
g:
	m.G0 = c - -64
	if j != 0 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, _consts[110]))
	if s <= b {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[111]))
	if t == 0 {
		goto f
	}
	u = t + b*20
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if 0 <= v {
		i = v
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if R != 1 {
		i = b
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 8
	return 0
o:
	*(*int32)(unsafe.Add(a, _consts[53])) = q
	j = -1
	goto g
p:
	return -1
l:
	w = 4480
	goto m
n:
	return 0
}
func Fn12195(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, e, I, J, K, o, j, L, p, q, r, b, s, N, O, t int32
	var u, v, P, Q, R, S, T, w, U, V, W, x, i, y, z, X int32
	var Y, Z, f, aa, ab, ac, A, k, c, ad, d, ae, af, ag, B, l int32
	var ah, ai, g, aj, ak, al, C, n, D, h, am, E, an, ao, ap, F int32
	var aq, ar, as, G, at, au, av, aw, ax, ay, az int32
	_ = ah
	if l1 == 0 {
		goto n
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[112]))))
	if H == 0 {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if I < 0 {
		goto p
	}
	K = Fn27949(m, e)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if K == 0 {
		j = o
		goto e
	}
	Fn27950(m, e)
	a = m.M
	j = o
e:
	if int32(uint32(j)>>5)&1 != 0 {
		goto q
	}
	if l2 != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[113])))
	if L == 0 {
		goto r
	}
	d = e
s:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if ae < 0 {
		goto t
	}
	ag = Fn27949(m, d)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag == 0 {
		l = B
		goto f
	}
	Fn27950(m, d)
	a = m.M
	l = B
f:
	if int32(uint32(l)>>5)&1 != 0 {
		goto c
	}
	ah = Fn27955(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if aj < 0 {
		goto u
	}
	al = Fn27949(m, g)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if al == 0 {
		n = C
		goto g
	}
	Fn27950(m, g)
	a = m.M
	n = C
g:
	if int32(uint32(n)>>5)&1 == 0 {
		goto c
	}
	if l0 != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[113]))) = -6
	return
h:
	return
n:
	if l0 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
o:
	if l0 != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[113]))) = -1
	return
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto y
p:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	j = J
	goto e
q:
	if l0 != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[113]))) = -6
	return
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -6
	goto A
c:
	if l0 != 0 {
		goto B
	}
C:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[113]))) = D
	h = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[114])))
	if h == D {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if am != l1+5012 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if E != 0 {
		goto D
	}
E:
	F = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if F != 0 {
		goto F
	}
G:
	G = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if G != 0 {
		goto H
	}
j:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[115])))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[114])))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[116])))
	m.T0[ay].(func(*base.Module, int32, int32))(m, aw, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
i:
	Fn28045(m, l1)
	a = m.M
	goto h
r:
	p = l1 + 4
	q = l1 + 5012
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[117]))) = p
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[118]))) = 5000
	r = -2
	b = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[114])))
	if b == 0 {
		c = r
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != q {
		c = r
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch N - 1 {
	case 0, 2:
		goto J
	case 1:
		goto K
	case 3:
		goto L
	default:
		c = 0
	}
b:
	if l0 != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[113]))) = c
	return
O:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = ad
	goto s
k:
	if i == 0 {
		goto I
	}
	goto O
J:
	c = -1
	goto b
l:
	v = -1
	P = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if u != P {
		c = v
		goto b
	}
	Q = Fn12188(m, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		c = v
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if S != 0 {
		i = 0
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(T) <= 255 {
		goto P
	}
Q:
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V < W {
		i = 0
		goto d
	}
	x = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	i = x
d:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[118])))
	if 4999 < uint32(y) {
		goto k
	}
	z = 5000 - y
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = Fn27978(m, p, 1, z, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == z {
		goto R
	}
S:
	if l0 != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[113]))) = -6
	return
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	t = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	u = t
	goto l
L:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = O
	goto l
a:
	return
P:
	w = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w < U {
		i = w
		goto d
	}
	goto Q
R:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if aa < 0 {
		goto V
	}
	ac = Fn27949(m, f)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if ac == 0 {
		k = A
		goto m
	}
	Fn27950(m, f)
	a = m.M
	k = A
m:
	if int32(uint32(k)>>5)&1 == 0 {
		goto k
	}
	goto S
V:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	k = ab
	goto m
T:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -6
	goto U
M:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	goto N
t:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	l = af
	goto f
u:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	n = ak
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -6
	goto w
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto C
D:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[115])))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[116])))
	m.T0[ao].(func(*base.Module, int32, int32))(m, an, E)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto E
F:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[115])))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[116])))
	m.T0[ar].(func(*base.Module, int32, int32))(m, aq, F)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto G
H:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[115])))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[116])))
	m.T0[au].(func(*base.Module, int32, int32))(m, at, G)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn12532(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, Q, c, n, B, o, C, p, R, g, D, q, r, E, s, S int32
	var h, F, t, u, G, v, T, i, H, w, x, I, y, U, z, J int32
	var A, d, e, j, k, K, V, L, N, W, O, X, f, b, l, Y int32
	P = m.G0
	m.G0 = P - 32
	Q = m.G0
	if Q < 0 {
		goto k
	}
	c = -1
	if l0 == 0 {
		b = c
		goto a
	}
	if 4 < uint32(l1) {
		b = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if int32(1)<<(uint(n)%32)&394 != 0 {
		goto l
	}
	B = 0
m:
	if B != 0 {
		d = l0
		e = l1
		j = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if 8 < uint32(C) {
		goto e
	}
	if int32(1)<<(uint(C)%32)&394 != 0 {
		g = o
		goto n
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p == 0 {
		b = c
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if R != 1 {
		b = c
		goto a
	}
	g = p
n:
	D = l1 + 1
	if D == 5 {
		b = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 8 < uint32(q) {
		goto f
	}
	if int32(1)<<(uint(q)%32)&394 == 0 {
		goto f
	}
	d = g
	e = D
	j = q
b:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(d)+56)))
	if k != 65535 {
		goto o
	}
	switch j - 1 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
g:
	N = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if N != 0 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if O == 0 {
		goto s
	}
	X = Fn12532(m, O, e+1)
	a = m.M
	f = X
d:
	if f == 65535 {
		goto t
	}
	if f != -1 {
		b = f
		goto a
	}
	l = k
c:
	Y = m.G0
	m.G0 = Y + 32
	return l
k:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = b
	goto c
l:
	B = base.B2i32(uint32(n) <= 8)
	goto m
f:
	r = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if r == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if 8 < uint32(E) {
		goto h
	}
	if int32(1)<<(uint(E)%32)&394 != 0 {
		h = r
		goto u
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if s == 0 {
		b = c
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if S != 1 {
		b = c
		goto a
	}
	h = s
u:
	F = l1 + 2
	if F == 5 {
		b = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 8 < uint32(t) {
		goto v
	}
	if int32(1)<<(uint(t)%32)&394 != 0 {
		d = h
		e = F
		j = t
		goto b
	}
v:
	u = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if u == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if 8 < uint32(G) {
		goto i
	}
	if int32(1)<<(uint(G)%32)&394 != 0 {
		i = u
		goto w
	}
i:
	v = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if v == 0 {
		b = c
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if T != 1 {
		b = c
		goto a
	}
	i = v
w:
	H = l1 + 3
	if H == 5 {
		b = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 8 < uint32(w) {
		goto x
	}
	if int32(1)<<(uint(w)%32)&394 != 0 {
		d = i
		e = H
		j = w
		goto b
	}
x:
	x = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if x == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if 8 < uint32(I) {
		goto j
	}
	if int32(1)<<(uint(I)%32)&394 != 0 {
		z = x
		goto y
	}
j:
	y = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if y == 0 {
		b = c
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if U != 1 {
		b = c
		goto a
	}
	z = y
y:
	J = l1 + 4
	if J == 5 {
		b = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if 8 < uint32(A) {
		b = c
		goto a
	}
	if int32(1)<<(uint(A)%32)&394 == 0 {
		b = c
		goto a
	}
	d = z
	e = J
	j = A
	goto b
o:
	l = k
	goto c
q:
	L = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if L != 0 {
		f = L
		goto d
	}
	goto g
p:
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if K == 0 {
		goto g
	}
	V = Fn12532(m, K, e+1)
	a = m.M
	f = V
	goto d
r:
	W = Fn12532(m, N, e+1)
	a = m.M
	f = W
	goto d
s:
	l = k
	goto c
t:
	l = k
	goto c
}
func Fn12937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, W, g, y, z, h, X, A, l, B, n, o, p, C, D, E int32
	var c, F, i, G, H, Y, Z, aa, d, ab, I, ac, J, ad, K, ae int32
	var af, b, ag, ah, L, N, q, r, O, s, ai, t, aj, P, ak, Q int32
	var al, am, an, ao, ap, u, aq, R, ar, S, as, at, au, j, T, av int32
	var U, v, w, V, x, f int32
	var k int64
	e = 0
	W = m.G0
	g = W - 80
	m.G0 = g
	if l1 == e {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if B == 0 {
		goto i
	}
	n = g
	o = e
	p = B
j:
	if uint32(o) <= 19 {
		goto k
	}
l:
	C = o + 1
	D = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if D != 0 {
		n = n + 4
		o = C
		p = D
		goto j
	}
	E = C
m:
	c = E
	F = 0
n:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if i == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if G <= 0 {
		goto c
	}
	H = G - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+H<<2)))
	b = Z
o:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	if l1 == 0 {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = ah
	N = l1
q:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if c == q {
		x = q
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if r == 0 {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c <= ao {
		j = r
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, _consts[120]))
	u = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, r, c<<2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if u == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	j = u
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if uint32(c) <= 19 {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if U != 0 {
		goto u
	}
f:
	x = c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	f = b
b:
	m.G0 = g + 80
	return f
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if z == 0 {
		goto g
	}
	h = z
v:
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if X == 1 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if A != 0 {
		h = A
		goto v
	}
g:
	l = 0
x:
	if l == 0 {
		f = e
		goto b
	}
	c = e
	F = l
	goto n
w:
	l = h
	goto x
i:
	E = e
	goto m
k:
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	goto l
c:
	aa = *(*int32)(unsafe.Add(a, _consts[121]))
	d = m.T0[aa].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if d == 0 {
		goto y
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(d))) = k
	b = d
	goto o
a:
	return 0
y:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I == 0 {
		goto z
	}
	J = 0
A:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ad + 1
	K = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, I, J, ae, 19, K)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = K
	goto b
z:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = ac
	goto A
p:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	L = F
	N = ag
	goto q
r:
	O = 4
	if uint32(c) <= uint32(O) {
		goto B
	}
	s = c
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	ai = *(*int32)(unsafe.Add(a, _consts[121]))
	t = m.T0[ai].(func(*base.Module, int32) int32)(m, s<<2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	if t != 0 {
		j = t
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if P == 0 {
		goto D
	}
	Q = 0
E:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = al + 1
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, P, Q, am, 19, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	f = b
	goto b
B:
	s = O
	goto C
D:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = ak
	goto E
s:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if R == 0 {
		goto F
	}
	S = 0
G:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = as + 1
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, R, S, at, 19, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	f = b
	goto b
F:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = ar
	goto G
t:
	T = c << 2
	if T != 0 {
		goto H
	}
I:
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = av
	goto d
H:
	base.MemoryCopy(m, j, g, T)
	goto I
u:
	v = U
	w = j
J:
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	V = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if V != 0 {
		v = V
		w = w + 4
		goto J
	}
	goto f
	goto f
}
func Fn13059(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, u, v, w, x, h, y, z, o, c, A, B, C, p, f int32
	var D, q, E, i, F, G, H, I, J, K, r, s, L, j, N, k int32
	var O, P, Q, R, S, T, U, V, W, X, Y, l, Z, aa, t, d int32
	var ab, ac, ad, ae, af, e, n, ag, ah, ai, aj, ak, al, am int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if b < g {
		goto g
	}
	if b <= g {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	j = *(*int32)(unsafe.Add(a, uint32(L+g<<2)))
	if j != 0 {
		goto i
	}
c:
	N = *(*int32)(unsafe.Add(a, _consts[121]))
	k = m.T0[N].(func(*base.Module, int32) int32)(m, 84)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if k != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = P + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, Q, R, S, 17, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	Fn12994(m, l0, 8699417, 9255513)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	return -1
g:
	u = Fn12689(m, 9299373)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn12703(m, u, 8919401)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = Fn12703(m, w, 9344683)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch z - 1 {
	case 0:
		goto k
	case 1:
		o = 1818
		goto d
	default:
	}
l:
	if h == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[122]))
	m.T0[B].(func(*base.Module, int32))(m, h)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto b
	}
a:
	return 0
d:
	c = 0
	Fn12997(m, l0, 2, o, c, c, h, 8639768, c, c, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto l
k:
	o = 3069
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ah + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, ai, aj, ak, 17, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
e:
	n = 0
	base.MemoryFill(m, e+4, n, int32(80))
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = e
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ag
	return n
j:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(ae+af<<2))) = k
	e = k
	goto e
i:
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if U == 0 {
		e = j
		goto e
	}
	V = Fn12689(m, 9299373)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn12703(m, V, 8920048)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	l = Fn12703(m, X, 9344683)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch aa - 1 {
	case 0:
		goto n
	case 1:
		t = 1818
		goto f
	default:
	}
o:
	if l == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[122]))
	m.T0[ac].(func(*base.Module, int32))(m, l)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
h:
	if b <= 0 {
		goto p
	}
	if 536870911 < uint32(b) {
		goto m
	}
	p = 1
	f = int32(uint32(b+p)>>(uint(p)%32)) + b
q:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	q = f << 2
	E = *(*int32)(unsafe.Add(a, _consts[120]))
	i = m.T0[E].(func(*base.Module, int32, int32) int32)(m, D, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if i == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = i
	if f <= b {
		goto c
	}
	r = b << 2
	s = q - r
	if s == 0 {
		goto c
	}
	base.MemoryFill(m, r+i, int32(0), s)
	goto c
p:
	f = 10
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = G + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, H, I, J, 17, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
f:
	d = 0
	Fn12997(m, l0, 2, t, d, d, l, 8639768, d, d, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto o
n:
	t = 3069
	goto f
}
func Fn13306(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, J, c, K, g, L, t, N, O, u, v, w, P, x, y, n int32
	var z, o, Q, p, A, B, R, C, q, S, h, T, U, V, W, X int32
	var D, E, Y, F, e, d, Z, aa, G, ab, b, ac, i, ad, ae, af int32
	var j, ag, ah, ai int32
	var r, H, aj, ak, al, s, I, k float64
	var f int64
	l = 0
	r = float64(0)
	J = m.G0
	c = J - 48
	m.G0 = c
	if l0 == l {
		goto b
	}
	if l1 != 1 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g <= 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	switch N - 1 {
	case 0, 8:
		goto j
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8814681
	Fn13230(m, l0, 11, 9315432, c+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	return
g:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8503873
	Fn13230(m, l0, 12, 9315432, c+32)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		goto b
	}
a:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8592135
	Fn13230(m, l0, 23, 9315432, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
j:
	u = 1
	v = g - u
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != u {
		goto k
	}
	x = l
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = x
	y = w + v<<2
	n = *(*int32)(unsafe.Add(a, uint32(y)))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o == z {
		k = r
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if Q <= 0 {
		k = r
		goto e
	}
	p = 0
	A = o
	H = r
	B = l
m:
	R = *(*int32)(unsafe.Add(a, uint32(A)+8))
	C = *(*int32)(unsafe.Add(a, uint32(R+p)))
	if C == 0 {
		goto n
	}
	q = Fn12523(m, C)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if q == 0 {
		goto o
	}
	al = Fn13237(m, q)
	a = m.M
	W = *(*int32)(unsafe.Add(a, _consts[122]))
	m.T0[W].(func(*base.Module, int32))(m, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	s = al
f:
	I = base.F64_add(H, s)
	D = B + 1
	E = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if D < Y {
		p = p + 4
		A = E
		H = I
		B = D
		goto m
	}
	k = I
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(F)+200))
	if e == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if d == 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	Z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aa - 1
	j = d
d:
	Fn13234(m, l0, j)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, ah, n)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
k:
	P = *(*int32)(unsafe.Add(a, uint32(w+g<<2-8)))
	x = P
	goto l
n:
	aj = *(*float64)(unsafe.Add(a, _consts[123]))
	s = aj
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h != 0 {
		goto p
	}
q:
	ak = *(*float64)(unsafe.Add(a, _consts[123]))
	s = ak
	goto f
p:
	T = *(*int32)(unsafe.Add(a, uint32(h)+132))
	U = *(*int32)(unsafe.Add(a, uint32(h)+128))
	Fn12269(m, T, 0, U, 12, h+136)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto q
c:
	G = 0
	ab = *(*int32)(unsafe.Add(a, _consts[121]))
	b = m.T0[ab].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if b != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		j = G
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+132))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+128))
	Fn12269(m, ad, 0, ae, 12, i+136)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	j = G
	goto d
r:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	j = b
	goto d
}
func Fn13344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, A, B, C, d, n, o, p, q, D, r, s, e, t, u, f int32
	var E, b, F, v, g, w, h, i, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, x, W, X, j, Y, k, Z, aa, ab int32
	var ac, ad, ae, af, y, ag, c, z, ah int32
	_ = ad
	l = 0
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < l {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if C != 49 {
		c = -6
		goto a
	}
	d = -2
	if l0 == 0 {
		c = d
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if o == n {
		goto e
	}
	q = o
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if D == 0 {
		goto g
	}
h:
	if l3 < 0 {
		goto i
	}
	if uint32(l3) < 16 {
		goto j
	}
	r = 2
	s = l3 - 16
k:
	e = s
	t = r
	u = 1
l:
	if 4 < uint32(l5) {
		c = d
		goto a
	}
	if l1 == -1 {
		goto m
	}
	f = l1
n:
	if 9 < uint32(f) {
		c = d
		goto a
	}
	if l2 != 8 {
		c = d
		goto a
	}
	if uint32(l4-10) < 4294967287 {
		c = d
		goto a
	}
	if uint32(e-16) < 4294967288 {
		c = d
		goto a
	}
	if base.B2i32(e == 8)&u != 0 {
		c = d
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, E, 1, 5836)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if b == 0 {
		c = -4
		goto a
	}
	v = 8
	base.MemoryFill(m, b+v, int32(0), int32(5828))
	if e == v {
		goto o
	}
	g = e
p:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 42
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l4 + 7
	w = int32(128) << (uint(l4) % 32)
	h = 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w - h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	i = h << (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	G = base.I32_div_u_s((l4+9)&255, int32(3))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i - h
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, H, i, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	L = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, L, N, 2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, S, 2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	x = int32(64) << (uint(l4) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = x
	W = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, W, x, 4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k << 2
	Z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Z == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aa == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto c
	}
	if j != 0 {
		goto q
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 666
	ac = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ac
	ad = Fn13345(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	z = -4
r:
	ah = m.G0
	m.G0 = ah + 32
	return z
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	z = c
	goto r
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	p = 8990
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	q = p
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 8991
	goto h
i:
	if uint32(l3) < 4294967281 {
		c = d
		goto a
	}
	r = l
	s = 0 - l3
	goto k
j:
	e = l3
	t = 1
	u = 0
	goto l
m:
	f = 6
	goto n
b:
	return 0
o:
	g = 9
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	af = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = k + j
	y = 3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = k*y - y
	ag = Fn13346(m, l0)
	a = m.M
	c = ag
	goto a
}
func Fn14737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d0, e, h, B, d1, d2, bo, d3, c, K, L, d4, d5, v, w, f int32
	var as, bp, at, bq, C, D, br, bs, au, bt, bu, av, bv, bw, bx, by int32
	var bz, N, d6, bA, aw, bB, ax, bC, ay, bD, bE, bF, bG, bH, O, bI int32
	var d7, P, bJ, bK, az, aA, Q, bL, bM, d8, R, bN, bO, d9, S, bP int32
	var bQ, bR, bS, E, bT, ea, T, bU, aB, aC, U, bV, bW, eb, V, bX int32
	var bY, ec, W, bZ, b0, b1, i, b2, ed, ee, ef, aD, eg, d, b3, X int32
	var Y, eh, ei, x, y, g, aE, b4, aF, b5, F, G, b6, b7, aG, b8 int32
	var b9, aH, ca, cb, cc, cd, ce, Z, ej, cf, aI, cg, aJ, ch, aK, ci int32
	var cj, ck, cl, cm, aa, cn, ek, ab, co, cp, aL, aM, ac, cq, cr, el int32
	var ad, cs, ct, em, ae, cu, cv, cw, cx, H, cy, en, af, cz, aN, aO int32
	var ag, cA, cB, eo, ah, cC, cD, ep, ai, cE, cF, cG, j, aP, cH, eq int32
	var er, es, et, k, eu, ev, ew, ex, ey, ez, b, cI, cJ, cK, cL, cM int32
	var cN, cO, l, n, o, cP, aQ, cQ, cR, cS, cT, aj, cU, aR, cV, aS int32
	var cW, aT, cX, aU, cY, aV, cZ, I, aW, aX, aY, aZ, p, c0, c1, c2 int32
	var c3, c4, c5, a0, c6, ak, al, am, a1, c7, c8, c9, da, a2, db, dc int32
	var dd, de, df, a3, dg, a4, dh, di, q, r, s, dj, a5, dk, dl, dm int32
	var dn, an, do, a6, dp, a7, dq, a8, dr, a9, ds, ba, dt, J, bb, bc int32
	var bd, be, t, du, dv, dw, dx, dy, dz, bf, dA, ao, ap, aq, bg, dB int32
	var dC, dD, dE, bh, dF, dG, dH, dI, dJ, bi, dK, bj, u, eA, eB, eC int32
	var eD, eE, eF, dL, eG, ar, bk, eH, dM, bl, z, bm, bn int32
	var dN, eI, dO, eJ, dP, dQ, eK, dR, eL, A, dS, eM, dT, dU, eN, dV int64
	var dW, eO, dX, eP, dY, dZ int64
	_ = d2
	d0 = m.G0
	e = d0 - 48
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.B2i32(d1 != 0) == 0 {
		goto j
	}
k:
	ed = Fn14451(m, l0, l1, 23369648, l3)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto d
	}
	z = ed
c:
	m.G0 = e + 48
	return z
l:
	ef = 23369648
	aD = 0
	eg = m.G0
	d = eg - 16
	if l1 != 0 {
		goto m
	}
	b3 = aD
n:
	if b3 == 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, _consts[130]))
	eh = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if eh&4 == 0 {
		goto p
	}
q:
	x = *(*int32)(unsafe.Add(a, _consts[132]))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if x < y {
		goto r
	}
	g = y
s:
	if g <= 0 {
		aa = aD
		goto t
	}
	aE = Y
	b4 = aD
	aF = X
	b5 = g
u:
	F = *(*int32)(unsafe.Add(a, uint32(aE)))
	G = *(*int32)(unsafe.Add(a, uint32(aF)))
	b6 = F ^ G
	b7 = 31
	aG = (F - G ^ G | b6 ^ F) >> (uint(b7) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aG
	b8 = -1
	b9 = aG ^ b8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b9
	aH = (G ^ (F ^ (G - F) | b6)) >> (uint(b7) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aH
	ca = aH ^ b8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ca
	cb = 1
	cc = ca&(aG|b4&b9) | aH&cb
	cd = 4
	ce = b5 - cb
	if ce != 0 {
		aE = aE + cd
		b4 = cc
		aF = aF + cd
		b5 = ce
		goto u
	}
	aa = cc
t:
	if x <= y {
		H = aa
		goto e
	}
	cn = x - g
	if cn&1 != 0 {
		goto v
	}
	aL = aa
	aM = g
w:
	if cn == 1 {
		H = aL
		goto e
	}
	ac = Y + aM<<2
	cq = x - aM
	cr = aL
x:
	el = *(*int32)(unsafe.Add(a, uint32(ac)))
	if el != 0 {
		goto y
	}
	ad = -1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad
	cs = -1
	ct = ad ^ cs
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ct
	em = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if em != 0 {
		goto A
	}
	ae = cs
B:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ae
	cu = ae ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cu
	cv = 1
	cw = cu&cv | ae&(ct&cv|cr&ad)
	cx = cq - 2
	if cx != 0 {
		ac = ac + 8
		cq = cx
		cr = cw
		goto x
	}
	H = cw
e:
	if y <= x {
		j = H
		goto a
	}
	cy = y - g
	if cy&1 != 0 {
		goto C
	}
	aN = H
	aO = g
D:
	if cy == 1 {
		j = aN
		goto a
	}
	ag = X + aO<<2
	cA = y - aO
	cB = aN
E:
	eo = *(*int32)(unsafe.Add(a, uint32(ag)))
	if eo != 0 {
		goto F
	}
	ah = -1
G:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	cC = -1
	cD = ah ^ cC
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cD
	ep = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if ep != 0 {
		goto H
	}
	ai = cC
I:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ai
	cE = ai ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cE
	cF = cE | ai&(cD|cB&ah)
	cG = cA - 2
	if cG != 0 {
		ag = ag + 8
		cA = cG
		cB = cF
		goto E
	}
	j = cF
a:
	aP = j
J:
	if aP == 0 {
		goto K
	}
	if 0 < aP {
		goto L
	}
	if l0 != l1 {
		goto M
	}
	b = h
N:
	if 7 <= B {
		goto O
	}
P:
	cK = 6
	if B <= cK {
		goto Q
	}
	cL = B
R:
	cM = cL << 2
	cN = 48 - cM
	if cN == 0 {
		goto f
	}
	base.MemoryFill(m, cM+e, int32(0), cN)
f:
	dN = int64(*(*uint32)(unsafe.Add(a, uint32(e)+40)))
	eI = int64(*(*uint32)(unsafe.Add(a, uint32(e)+24)))
	dO = dN + eI
	eJ = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	dP = dO + eJ
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(dP)
	dQ = int64(*(*uint32)(unsafe.Add(a, uint32(e)+44)))
	eK = int64(*(*uint32)(unsafe.Add(a, uint32(e)+28)))
	dR = dQ + eK
	eL = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	A = 32
	dS = dR + eL + int64(uint64(dP)>>(uint(A)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(dS)
	eM = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	dT = int64(*(*uint32)(unsafe.Add(a, uint32(e)+32)))
	dU = dO + eM + int64(uint64(dS)>>(uint(A)%64)) + dT
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(dU)
	eN = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	dV = int64(*(*uint32)(unsafe.Add(a, uint32(e)+36)))
	dW = dR + eN + dV + int64(uint64(dU)>>(uint(A)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(dW)
	eO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	dX = eO + (dN + dT) + int64(uint64(dW)>>(uint(A)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(dX)
	eP = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	dY = eP + (dV + dQ) + int64(uint64(dX)>>(uint(A)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(dY)
	cO = 1
	dZ = int64(uint64(dY) >> (uint(A) % 64))
	if dZ != 0 {
		goto S
	}
	dh = cO
T:
	if dh&1 != 0 {
		goto U
	}
	di = e
V:
	q = e
	r = b
	s = 23369824
	dj = 6
	a5 = 0
W:
	dk = *(*int32)(unsafe.Add(a, uint32(r)))
	dl = dk - a5
	dm = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(q))) = dl - dm
	if uint32(dk) < uint32(a5) {
		goto X
	}
	dn = 0
Y:
	an = 4
	do = *(*int32)(unsafe.Add(a, uint32(r+an)))
	a6 = dn - base.B2i32(uint32(dl) < uint32(dm)) + do
	dp = *(*int32)(unsafe.Add(a, uint32(s+an)))
	*(*int32)(unsafe.Add(a, uint32(q+4))) = a6 - dp
	a7 = 8
	dq = *(*int32)(unsafe.Add(a, uint32(r+a7)))
	a8 = dq - base.B2i32(uint32(a6) < uint32(dp)) - base.B2i32(uint32(do) < uint32(a6))
	dr = *(*int32)(unsafe.Add(a, uint32(s+a7)))
	*(*int32)(unsafe.Add(a, uint32(q+a7))) = a8 - dr
	a9 = 12
	ds = *(*int32)(unsafe.Add(a, uint32(r+a9)))
	ba = ds - base.B2i32(uint32(a8) < uint32(dr)) - base.B2i32(uint32(dq) < uint32(a8))
	dt = *(*int32)(unsafe.Add(a, uint32(s+a9)))
	*(*int32)(unsafe.Add(a, uint32(q+a9))) = ba - dt
	J = base.B2i32(uint32(ba) < uint32(dt)) + base.B2i32(uint32(ds) < uint32(ba))
	bb = 16
	bc = q + bb
	bd = s + bb
	be = r + bb
	t = dj - an
	if uint32(an) <= uint32(t) {
		q = bc
		r = be
		s = bd
		dj = t
		a5 = J
		goto W
	}
	if t == 0 {
		bj = J
		goto g
	}
	if t&1 != 0 {
		goto Z
	}
	dx = bc
	dy = be
	dz = bd
	bf = J
	dA = t
aa:
	if t == 1 {
		bj = bf
		goto g
	}
	ao = dx
	ap = dy
	aq = dz
	bg = bf
	dB = dA
ab:
	dC = *(*int32)(unsafe.Add(a, uint32(ap)))
	dD = dC - bg
	dE = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = dD - dE
	bh = 4
	dF = *(*int32)(unsafe.Add(a, uint32(ap+bh)))
	dG = base.B2i32(uint32(dD) < uint32(dE)) + base.B2i32(uint32(dC) < uint32(bg))
	dH = dF - dG
	dI = *(*int32)(unsafe.Add(a, uint32(aq+bh)))
	*(*int32)(unsafe.Add(a, uint32(ao+bh))) = dH - dI
	dJ = base.B2i32(uint32(dH) < uint32(dI)) + base.B2i32(uint32(dF) < uint32(dG))
	bi = 8
	dK = dB - 2
	if dK != 0 {
		ao = ao + bi
		ap = ap + bi
		aq = aq + bi
		bg = dJ
		dB = dK
		goto ab
	}
	bj = dJ
g:
	if bj != 0 {
		goto ac
	}
	u = e
ad:
	eA = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b))) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eF
	dL = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dL
	eG = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = dL
	bk = eG + 24 - 4
ae:
	eH = *(*int32)(unsafe.Add(a, uint32(bk)))
	if eH != 0 {
		bl = ar
		goto af
	}
	dM = 1
	if dM < ar {
		ar = ar - dM
		bk = bk - 4
		goto ae
	}
	bl = 0
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bl
	if bl == 0 {
		goto ag
	}
ah:
	z = cO
	goto c
j:
	d2 = 23369748
	bo = 0
	d3 = m.G0
	c = d3 - 16
	if l1 == 0 {
		goto ai
	}
	K = *(*int32)(unsafe.Add(a, _consts[133]))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if d4&4 == 0 {
		goto aj
	}
ak:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, _consts[134]))
	if v < w {
		goto al
	}
	f = w
am:
	if f <= 0 {
		O = bo
		goto an
	}
	as = L
	bp = bo
	at = K
	bq = f
ao:
	C = *(*int32)(unsafe.Add(a, uint32(as)))
	D = *(*int32)(unsafe.Add(a, uint32(at)))
	br = C ^ D
	bs = 31
	au = (C - D ^ D | br ^ C) >> (uint(bs) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au
	bt = -1
	bu = au ^ bt
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bu
	av = (D ^ (C ^ (D - C) | br)) >> (uint(bs) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av
	bv = av ^ bt
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bv
	bw = 1
	bx = bv&(au|bp&bu) | av&bw
	by = 4
	bz = bq - bw
	if bz != 0 {
		as = as + by
		bp = bx
		at = at + by
		bq = bz
		goto ao
	}
	O = bx
an:
	if v <= w {
		E = O
		goto h
	}
	bI = v - f
	if bI&1 != 0 {
		goto ap
	}
	az = O
	aA = f
aq:
	if bI == 1 {
		E = az
		goto h
	}
	Q = L + aA<<2
	bL = v - aA
	bM = az
ar:
	d8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if d8 != 0 {
		goto as
	}
	R = -1
at:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	bN = -1
	bO = R ^ bN
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bO
	d9 = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if d9 != 0 {
		goto au
	}
	S = bN
av:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	bP = S ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bP
	bQ = 1
	bR = bP&bQ | S&(bO&bQ|bM&R)
	bS = bL - 2
	if bS != 0 {
		Q = Q + 8
		bL = bS
		bM = bR
		goto ar
	}
	E = bR
h:
	if w <= v {
		i = E
		goto b
	}
	bT = w - f
	if bT&1 != 0 {
		goto aw
	}
	aB = E
	aC = f
ax:
	if bT == 1 {
		i = aB
		goto b
	}
	U = K + aC<<2
	bV = w - aC
	bW = aB
ay:
	eb = *(*int32)(unsafe.Add(a, uint32(U)))
	if eb != 0 {
		goto az
	}
	V = -1
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	bX = -1
	bY = V ^ bX
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bY
	ec = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if ec != 0 {
		goto aB
	}
	W = bX
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	bZ = W ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bZ
	b0 = bZ | W&(bY|bW&V)
	b1 = bV - 2
	if b1 != 0 {
		U = U + 8
		bV = b1
		bW = b0
		goto ay
	}
	i = b0
b:
	b2 = i
aD:
	if b2 < 0 {
		goto l
	}
	goto k
ai:
	b2 = 0 - base.B2i32(l1 == 0)
	goto aD
aE:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d6 = *(*int32)(unsafe.Add(a, _consts[134]))
	bA = N - d6
	if bA != 0 {
		i = bA
		goto b
	}
	aw = 0
	if N <= aw {
		i = aw
		goto b
	}
	bB = N<<2 - 4
	ax = bB + K
	bC = N + 1
	ay = L + bB
aF:
	bD = *(*int32)(unsafe.Add(a, uint32(ay)))
	bE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bD == bE {
		goto aG
	}
	if uint32(bE) < uint32(bD) {
		goto aH
	}
	bH = -1
aI:
	i = bH
	goto b
aj:
	d5 = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	if d5&4 == 0 {
		goto aE
	}
	goto ak
al:
	f = v
	goto am
aG:
	bF = 4
	bG = bC - 1
	if 2 <= bG {
		ax = ax - bF
		bC = bG
		ay = ay - bF
		goto aF
	}
	i = aw
	goto b
aH:
	bH = 1
	goto aI
ap:
	d7 = *(*int32)(unsafe.Add(a, uint32(L+f<<2)))
	if d7 != 0 {
		goto aJ
	}
	P = -1
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	bJ = P ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bJ
	bK = 1
	az = bJ&bK | P&O
	aA = f + bK
	goto aq
aJ:
	P = 0
	goto aK
as:
	R = 0
	goto at
au:
	S = 0
	goto av
aw:
	ea = *(*int32)(unsafe.Add(a, uint32(K+f<<2)))
	if ea != 0 {
		goto aL
	}
	T = -1
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	bU = T ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bU
	aB = bU | T&E
	aC = f + 1
	goto ax
aL:
	T = 0
	goto aM
az:
	V = 0
	goto aA
aB:
	W = 0
	goto aC
d:
	return 0
m:
	b3 = ef
	goto n
o:
	aP = base.B2i32(l1 == 0) - 0
	goto J
aN:
	Z = *(*int32)(unsafe.Add(a, _consts[132]))
	ej = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cf = Z - ej
	if cf != 0 {
		j = cf
		goto a
	}
	aI = 0
	if Z <= aI {
		j = aI
		goto a
	}
	cg = Z<<2 - 4
	aJ = cg + X
	ch = Z + 1
	aK = Y + cg
aO:
	ci = *(*int32)(unsafe.Add(a, uint32(aK)))
	cj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if ci == cj {
		goto aP
	}
	if uint32(cj) < uint32(ci) {
		goto aQ
	}
	cm = -1
aR:
	j = cm
	goto a
p:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ei&4 == 0 {
		goto aN
	}
	goto q
r:
	g = x
	goto s
aP:
	ck = 4
	cl = ch - 1
	if 2 <= cl {
		aJ = aJ - ck
		ch = cl
		aK = aK - ck
		goto aO
	}
	j = aI
	goto a
aQ:
	cm = 1
	goto aR
v:
	ek = *(*int32)(unsafe.Add(a, uint32(Y+g<<2)))
	if ek != 0 {
		goto aS
	}
	ab = -1
aT:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ab
	co = ab ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = co
	cp = 1
	aL = co&cp | ab&aa
	aM = g + cp
	goto w
aS:
	ab = 0
	goto aT
y:
	ad = 0
	goto z
A:
	ae = 0
	goto B
C:
	en = *(*int32)(unsafe.Add(a, uint32(X+g<<2)))
	if en != 0 {
		goto aU
	}
	af = -1
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = af
	cz = af ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cz
	aN = cz | af&H
	aO = g + 1
	goto D
aU:
	af = 0
	goto aV
F:
	ah = 0
	goto G
H:
	ai = 0
	goto I
K:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cH
	z = 1
	goto c
L:
	if l0 == l1 {
		z = 1
		goto c
	}
	eq = Fn14411(m, l0, l1)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto d
	}
	z = base.B2i32(eq != 0)
	goto c
M:
	es = Fn14412(m, l0, 6)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto d
	}
	if es != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l0)))
		eu = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(k))) = eu
		ev = *(*int32)(unsafe.Add(a, uint32(h)+4))
		*(*int32)(unsafe.Add(a, uint32(k)+4)) = ev
		ew = *(*int32)(unsafe.Add(a, uint32(h)+8))
		*(*int32)(unsafe.Add(a, uint32(k)+8)) = ew
		ex = *(*int32)(unsafe.Add(a, uint32(h)+12))
		*(*int32)(unsafe.Add(a, uint32(k)+12)) = ex
		ey = *(*int32)(unsafe.Add(a, uint32(h)+16))
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = ey
		ez = *(*int32)(unsafe.Add(a, uint32(h)+20))
		*(*int32)(unsafe.Add(a, uint32(k)+20)) = ez
		b = k
		goto N
	}
	z = 0
	goto c
O:
	cI = B<<2 - 24
	if cI != 0 {
		goto aW
	}
aX:
	if 11 < uint32(B) {
		goto f
	}
	goto P
aW:
	cJ = 24
	base.MemoryCopy(m, e+cJ, h+cJ, cI)
	goto aX
Q:
	cL = cK
	goto R
S:
	l = b
	n = b
	o = base.I32_wrap_i64(dZ)*24 + 23369800
	cP = 6
	aQ = 0
aY:
	cQ = *(*int32)(unsafe.Add(a, uint32(n)))
	cR = cQ - aQ
	cS = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(l))) = cR - cS
	if uint32(cQ) < uint32(aQ) {
		goto aZ
	}
	cT = 0
a0:
	aj = 4
	cU = *(*int32)(unsafe.Add(a, uint32(n+aj)))
	aR = cT - base.B2i32(uint32(cR) < uint32(cS)) + cU
	cV = *(*int32)(unsafe.Add(a, uint32(o+aj)))
	*(*int32)(unsafe.Add(a, uint32(l+4))) = aR - cV
	aS = 8
	cW = *(*int32)(unsafe.Add(a, uint32(n+aS)))
	aT = cW - base.B2i32(uint32(aR) < uint32(cV)) - base.B2i32(uint32(cU) < uint32(aR))
	cX = *(*int32)(unsafe.Add(a, uint32(o+aS)))
	*(*int32)(unsafe.Add(a, uint32(l+aS))) = aT - cX
	aU = 12
	cY = *(*int32)(unsafe.Add(a, uint32(n+aU)))
	aV = cY - base.B2i32(uint32(aT) < uint32(cX)) - base.B2i32(uint32(cW) < uint32(aT))
	cZ = *(*int32)(unsafe.Add(a, uint32(o+aU)))
	*(*int32)(unsafe.Add(a, uint32(l+aU))) = aV - cZ
	I = base.B2i32(uint32(aV) < uint32(cZ)) + base.B2i32(uint32(cY) < uint32(aV))
	aW = 16
	aX = l + aW
	aY = o + aW
	aZ = n + aW
	p = cP - aj
	if uint32(aj) <= uint32(p) {
		l = aX
		n = aZ
		o = aY
		cP = p
		aQ = I
		goto aY
	}
	if p == 0 {
		a4 = I
		goto i
	}
	if p&1 != 0 {
		goto a1
	}
	c3 = aX
	c4 = aZ
	c5 = aY
	a0 = I
	c6 = p
a2:
	if p == 1 {
		a4 = a0
		goto i
	}
	ak = c3
	al = c4
	am = c5
	a1 = a0
	c7 = c6
a3:
	c8 = *(*int32)(unsafe.Add(a, uint32(al)))
	c9 = c8 - a1
	da = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = c9 - da
	a2 = 4
	db = *(*int32)(unsafe.Add(a, uint32(al+a2)))
	dc = base.B2i32(uint32(c9) < uint32(da)) + base.B2i32(uint32(c8) < uint32(a1))
	dd = db - dc
	de = *(*int32)(unsafe.Add(a, uint32(am+a2)))
	*(*int32)(unsafe.Add(a, uint32(ak+a2))) = dd - de
	df = base.B2i32(uint32(dd) < uint32(de)) + base.B2i32(uint32(db) < uint32(dc))
	a3 = 8
	dg = c7 - 2
	if dg != 0 {
		ak = ak + a3
		al = al + a3
		am = am + a3
		a1 = df
		c7 = dg
		goto a3
	}
	a4 = df
i:
	dh = base.B2i32(a4 != 0)
	goto T
aZ:
	cT = -1
	goto a0
a1:
	c0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	c1 = c0 - I
	c2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = c1 - c2
	bm = 20
	c3 = l + bm
	c4 = n + bm
	c5 = o + bm
	a0 = base.B2i32(uint32(c1) < uint32(c2)) + base.B2i32(uint32(c0) < uint32(I))
	c6 = p - 1
	goto a2
U:
	di = b
	goto V
X:
	dn = -1
	goto Y
Z:
	du = *(*int32)(unsafe.Add(a, uint32(be)))
	dv = du - J
	dw = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = dv - dw
	bn = 20
	dx = q + bn
	dy = r + bn
	dz = s + bn
	bf = base.B2i32(uint32(dv) < uint32(dw)) + base.B2i32(uint32(du) < uint32(J))
	dA = t - 1
	goto aa
ac:
	u = di
	goto ad
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto ah
}
func Fn14752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, C, D, ak, al, am, an, E, ao, ap, j, F, k, aq, G, H int32
	var I, l, ar, J, K, b, n, c, e, f, L, o, N, d, O, P int32
	var p, as, Q, at, q, au, r, R, av, S, aw, ax, s, ay, T, U int32
	var t, V, az, W, X, u, g, Y, Z, aA, aa, v, w, ab, x, aB int32
	var y, ac, ad, aC, ae, af, aD, ag, ah, h, aE, i, z, aF, ai, A int32
	var aj int32
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if C == B {
		goto c
	}
	if l0 == l1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = Fn14412(m, l0, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto e
	}
	if am == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < E {
		goto g
	}
	l = E
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = ar
	K = l
i:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = K - 1
	c = base.I32_div_s(J, int32(32))
	if c < n {
		goto j
	}
	if n != c {
		goto a
	}
k:
	t = b + c<<2
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = base.I32_rem_s(az, int32(32))
	X = int32(uint32(V) >> (uint(W) % 32))
	if X == 0 {
		goto a
	}
	u = W
	g = X
	Y = V
l:
	if u != 0 {
		goto m
	}
	Z = 0
n:
	*(*int32)(unsafe.Add(a, uint32(t))) = Z
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA ^ g
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aa != 0 {
		goto o
	}
p:
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	ag = base.I32_rem_s(aD, int32(32))
	ah = int32(uint32(af) >> (uint(ag) % 32))
	if ah != 0 {
		u = ag
		g = ah
		Y = af
		goto l
	}
a:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < h {
		goto q
	}
	aj = h
r:
	if aj == 0 {
		goto s
	}
t:
	return 1
c:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D
	return 1
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = C
	K = ak
	goto i
e:
	return 0
f:
	return 0
g:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = ao
	F = B
	k = ap
u:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	G = 4
	H = F + 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if H < I {
		j = j + G
		F = H
		k = k + G
		goto u
	}
	l = I
	goto h
j:
	e = n
v:
	f = b + e<<2
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if L != 0 {
		goto w
	}
x:
	U = e - 1
	if c < U {
		e = U
		goto v
	}
	goto k
w:
	o = b + (e-c)<<2
	N = o - 4
	d = L
y:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if O != 0 {
		goto z
	}
A:
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = base.I32_rem_s(ax, int32(32))
	*(*int32)(unsafe.Add(a, uint32(o))) = aw ^ int32(uint32(d)>>(uint(s)%32))
	if s != 0 {
		goto B
	}
C:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if T != 0 {
		d = T
		goto y
	}
	goto x
z:
	P = O
	p = l2 + 8
D:
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = as - P
	at = base.I32_div_s(Q, int32(-32))
	q = f + at<<2
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	r = base.I32_rem_s(Q, int32(32))
	*(*int32)(unsafe.Add(a, uint32(q))) = au ^ int32(uint32(d)>>(uint(r)%32))
	if r != 0 {
		goto E
	}
F:
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if S != 0 {
		P = S
		p = p + 4
		goto D
	}
	goto A
E:
	R = q - 4
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = int32(int64(av) ^ int64(d<<(uint(32-r)%32)))
	goto F
B:
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = int32(int64(ay) ^ int64(d<<(uint(32-s)%32)))
	goto C
m:
	Z = int32(base.Ui32(int32(-1))>>(uint(32-u)%32)) & Y
	goto n
o:
	v = aa
	w = l2 + 8
G:
	ab = base.I32_div_s(v, int32(32))
	x = b + ab<<2
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	y = v - ab<<5
	*(*int32)(unsafe.Add(a, uint32(x))) = int32(int64(aB) ^ int64(g<<(uint(y)%32)))
	if y == 0 {
		goto b
	}
	ac = int32(uint32(g) >> (uint(32-y) % 32))
	if ac == 0 {
		goto b
	}
	ad = x + 4
	aC = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aC ^ ac
b:
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	if ae != 0 {
		v = ae
		w = w + 4
		goto G
	}
	goto p
q:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = h
	z = aE + h<<2 - 4
H:
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if aF != 0 {
		A = i
		goto I
	}
	ai = 1
	if ai < i {
		i = i - ai
		z = z - 4
		goto H
	}
	A = 0
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	aj = A
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto t
}
func Fn15085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, N, g, h, O, q, P, Q, r, R, S, T, U, s, V, W int32
	var t, X, Y, u, Z, f, aa, i, v, ab, ac, ad, w, ae, af, ag int32
	var ah, x, ai, aj, y, d, ak, al, am, z, an, j, A, ao, ap, B int32
	var aq, c, k, l, C, ar, as, at, e, n, o, D, au, E, av, F int32
	var p, aw, ax, G, H, I, ay, az, J, aA, aB, aC, aD, aE, K, aF int32
	var b, aG int32
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h&49648 == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if O == 0 {
		goto c
	}
	if h != 256 {
		goto h
	}
	r = 0
	R = Fn15546(m, l0, r, l1, r)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	b = R
b:
	aG = m.G0
	m.G0 = aG + 32
	return b
g:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W & -2051
	if l1 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = l0 + 4
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aa != l1 {
		goto j
	}
	i = l1
	v = f
k:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if ab != 0 {
		j = i
		A = v
		goto e
	}
	Fn15026(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15027(m, 8976636, 169, 8717192)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 6, 134, w, w)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	b = 0
	goto b
l:
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8976636, 150, 8717192)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	s = 0
	Fn15028(m, 6, 189, s, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	b = 0
	goto b
h:
	if h != 128 {
		goto l
	}
	q = 0
	P = Fn15544(m, l0, q, l1, q)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		b = P
		goto b
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D != 0 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+44))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	if E == 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(E)+108))
	F = av
o:
	p = m.T0[au].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	if p == 0 {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	G = p
	H = ax
q:
	I = *(*int32)(unsafe.Add(a, uint32(H)+48))
	if I == 0 {
		goto r
	}
	aB = m.T0[I].(func(*base.Module, int32, int32) int32)(m, G, l2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	b = aB
	goto b
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if C == c {
		e = c
		n = k
		o = l
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ar == 0 {
		goto s
	}
t:
	Fn15079(m, C)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	e = c
	n = k
	o = l
	goto d
u:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15079(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	B = d + 36
	aq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aq == 0 {
		e = d
		n = B
		o = f
		goto d
	}
	c = d
	k = B
	l = f
	goto f
e:
	c = j
	k = j + 36
	l = A
	goto f
j:
	af = Fn15084(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ah != 0 {
		j = l1
		A = f
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x != 0 {
		goto w
	}
	y = 9082591
x:
	d = Fn15147(m, 0, 1, y, 9357320, 9810, 9811, 9812)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if d != 0 {
		goto u
	}
	Fn15026(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn15027(m, 8976636, 190, 8717192)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	z = 0
	Fn15028(m, 6, 134, z, z)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	b = 0
	goto b
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t != 0 {
		goto y
	}
	Fn15026(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15027(m, 8976636, 161, 8717192)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 6, 139, u, u)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	b = 0
	goto b
y:
	i = t
	v = l0 + 4
	goto k
v:
	b = 0
	goto b
w:
	ai = Fn16136(m, x)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	y = ai
	goto x
s:
	as = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = as + 1
	goto t
p:
	Fn15026(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn15027(m, 8976636, 211, 8717192)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	K = 0
	Fn15028(m, 6, 134, K, K)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	b = 0
	goto b
m:
	G = D
	H = e
	goto q
n:
	F = 0
	goto o
r:
	Fn15026(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn15027(m, 8976636, 217, 8717192)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	J = 0
	Fn15028(m, 6, 134, J, J)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	b = 0
	goto b
}
func Fn15748(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, aQ, b, I, j, J, aR, K, L, g, aS, c, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, N, d, a7, a8, O, k int32
	var P, a9, Q, R, l, S, n, T, ba, U, V, o, W, p, X, bb int32
	var Y, Z, q, bc, bd, be, bf, bg, bh, aa, r, ab, bi, ac, ad, s int32
	var bj, bk, bl, ae, t, af, bm, ag, ah, u, bn, bo, bp, ai, v, aj int32
	var bq, ak, al, w, br, bs, am, x, an, bt, ao, ap, y, bu, bv, bw int32
	var aq, z, ar, bx, as, at, f, by, bz, bA, bB, bC, au, A, av, bD int32
	var aw, ax, B, bE, bF, bG, bH, bI, ay, C, az, bJ, aA, aB, D, bK int32
	var bL, bM, bN, bO, aC, E, aD, bP, aE, aF, F, bQ, bR, bS, bT, bU int32
	var aG, G, aH, bV, aI, aJ, h, bW, aK, H, aL, bX, aM, aN, i, bY int32
	var bZ, aO, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, aP int32
	e = 0
	aQ = m.G0
	b = aQ - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if l1 == e {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I == 0 {
		goto d
	}
	j = l1
	J = I
r:
	aR = Fn28015(m, 8624902, J)
	a = m.M
	if aR == 0 {
		goto s
	}
	K = j + 20
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L != 0 {
		j = K
		J = L
		goto r
	}
d:
	g = 0
t:
	if g != 0 {
		goto u
	}
v:
	if l1 == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if O == 0 {
		goto e
	}
	k = l1
	P = O
w:
	a9 = Fn28015(m, 8632053, P)
	a = m.M
	if a9 == 0 {
		goto x
	}
	Q = k + 20
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R != 0 {
		k = Q
		P = R
		goto w
	}
e:
	l = 0
y:
	if l1 == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if S == 0 {
		goto f
	}
	n = l1
	T = S
z:
	ba = Fn28015(m, 8768509, T)
	a = m.M
	if ba == 0 {
		goto A
	}
	U = n + 20
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V != 0 {
		n = U
		T = V
		goto z
	}
f:
	o = 0
B:
	if l1 == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	if W == 0 {
		goto g
	}
	p = l1
	X = W
C:
	bb = Fn28015(m, 8624217, X)
	a = m.M
	if bb == 0 {
		goto D
	}
	Y = p + 20
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z != 0 {
		p = Y
		X = Z
		goto C
	}
g:
	q = 0
E:
	if l != 0 {
		goto F
	}
G:
	if q != 0 {
		goto H
	}
I:
	if o != 0 {
		goto J
	}
K:
	if l1 == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aa == 0 {
		goto h
	}
	r = l1
	ab = aa
L:
	bi = Fn28015(m, 8418422, ab)
	a = m.M
	if bi == 0 {
		goto M
	}
	ac = r + 20
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad != 0 {
		r = ac
		ab = ad
		goto L
	}
h:
	s = 0
N:
	if s != 0 {
		goto O
	}
P:
	if l1 == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ae == 0 {
		goto i
	}
	t = l1
	af = ae
Q:
	bm = Fn28015(m, 8599056, af)
	a = m.M
	if bm == 0 {
		goto R
	}
	ag = t + 20
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah != 0 {
		t = ag
		af = ah
		goto Q
	}
i:
	u = 0
S:
	if u != 0 {
		goto T
	}
U:
	if l1 == 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ai == 0 {
		goto j
	}
	v = l1
	aj = ai
V:
	bq = Fn28015(m, 8726845, aj)
	a = m.M
	if bq == 0 {
		goto W
	}
	ak = v + 20
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al != 0 {
		v = ak
		aj = al
		goto V
	}
j:
	w = 0
X:
	if w != 0 {
		goto Y
	}
Z:
	if l1 == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	if am == 0 {
		goto k
	}
	x = l1
	an = am
aa:
	bt = Fn28015(m, 8418415, an)
	a = m.M
	if bt == 0 {
		goto ab
	}
	ao = x + 20
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap != 0 {
		x = ao
		an = ap
		goto aa
	}
k:
	y = 0
ac:
	if y != 0 {
		goto ad
	}
ae:
	if l1 == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aq == 0 {
		goto l
	}
	z = l1
	ar = aq
af:
	bx = Fn28015(m, 8934631, ar)
	a = m.M
	if bx == 0 {
		goto ag
	}
	as = z + 20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at != 0 {
		z = as
		ar = at
		goto af
	}
l:
	f = 0
ah:
	if f != 0 {
		goto ai
	}
aj:
	if l1 == 0 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	if au == 0 {
		goto m
	}
	A = l1
	av = au
ak:
	bD = Fn28015(m, 8623400, av)
	a = m.M
	if bD == 0 {
		goto al
	}
	aw = A + 20
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax != 0 {
		A = aw
		av = ax
		goto ak
	}
m:
	B = 0
am:
	if B != 0 {
		goto an
	}
ao:
	if l1 == 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ay == 0 {
		goto n
	}
	C = l1
	az = ay
ap:
	bJ = Fn28015(m, 8768485, az)
	a = m.M
	if bJ == 0 {
		goto aq
	}
	aA = C + 20
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB != 0 {
		C = aA
		az = aB
		goto ap
	}
n:
	D = 0
ar:
	if D != 0 {
		goto as
	}
at:
	if l1 == 0 {
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aC == 0 {
		goto o
	}
	E = l1
	aD = aC
au:
	bP = Fn28015(m, 8412856, aD)
	a = m.M
	if bP == 0 {
		goto av
	}
	aE = E + 20
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF != 0 {
		E = aE
		aD = aF
		goto au
	}
o:
	F = 0
aw:
	if F != 0 {
		goto ax
	}
ay:
	if l1 == 0 {
		goto p
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aG == 0 {
		goto p
	}
	G = l1
	aH = aG
az:
	bV = Fn28015(m, 8445663, aH)
	a = m.M
	if bV == 0 {
		goto aA
	}
	aI = G + 20
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ != 0 {
		G = aI
		aH = aJ
		goto az
	}
p:
	h = 0
aB:
	if h != 0 {
		goto aC
	}
aD:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15758(m, l0, b1, b2, b3)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15760(m, l0, b5)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aP = 1
aE:
	m.G0 = b + 32
	return aP
b:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn14406(m, b7)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn14406(m, b9)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn14406(m, cb)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn14406(m, cd)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aP = 0
	goto aE
s:
	g = j
	goto t
u:
	aS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aS != 4 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if c == 0 {
		goto b
	}
	aT = Fn15931(m, 9163866, c)
	a = m.M
	if aT == 0 {
		goto aF
	}
	aU = Fn15931(m, 9192416, c)
	a = m.M
	if aU == 0 {
		goto aG
	}
	aV = Fn15931(m, 9168193, c)
	a = m.M
	if aV == 0 {
		goto aH
	}
	aW = Fn15931(m, 9182591, c)
	a = m.M
	if aW == 0 {
		goto aI
	}
	aX = Fn15931(m, 9192192, c)
	a = m.M
	if aX == 0 {
		goto aJ
	}
	aY = Fn15931(m, 9173840, c)
	a = m.M
	if aY == 0 {
		goto aK
	}
	aZ = Fn15931(m, 9163876, c)
	a = m.M
	if aZ == 0 {
		goto aL
	}
	a0 = Fn15931(m, 9192426, c)
	a = m.M
	if a0 == 0 {
		goto aM
	}
	a1 = Fn15931(m, 9168203, c)
	a = m.M
	if a1 == 0 {
		goto aN
	}
	a2 = Fn15931(m, 9182601, c)
	a = m.M
	if a2 == 0 {
		goto aO
	}
	a3 = Fn15931(m, 9192202, c)
	a = m.M
	if a3 == 0 {
		goto aP
	}
	a4 = Fn15931(m, 9209130, c)
	a = m.M
	if a4 == 0 {
		goto aQ
	}
	a5 = Fn15931(m, 9182908, c)
	a = m.M
	if a5 == 0 {
		goto aR
	}
	a6 = Fn15931(m, 9169144, c)
	a = m.M
	if a6 != 0 {
		goto aS
	}
	N = 23447724
aT:
	d = N
c:
	if d == 0 {
		goto b
	}
	a7 = Fn15751(m, l0, d)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto b
	}
	goto v
aF:
	d = 23447360
	goto c
aG:
	d = 23447388
	goto c
aH:
	d = 23447416
	goto c
aI:
	d = 23447444
	goto c
aJ:
	d = 23447472
	goto c
aK:
	d = 23447500
	goto c
aL:
	d = 23447528
	goto c
aM:
	d = 23447556
	goto c
aN:
	d = 23447584
	goto c
aO:
	d = 23447612
	goto c
aP:
	d = 23447640
	goto c
aQ:
	d = 23447668
	goto c
aR:
	d = 23447696
	goto c
aS:
	N = 0
	goto aT
a:
	return 0
x:
	l = k
	goto y
A:
	o = n
	goto B
D:
	q = p
	goto E
F:
	bc = Fn15988(m, l, b+28)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto b
	}
	goto G
H:
	be = Fn15988(m, q, b+24)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		goto b
	}
	goto I
J:
	bg = Fn15988(m, o, b+20)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		goto b
	}
	goto K
M:
	s = r
	goto N
O:
	bj = Fn15974(m, s, b+12)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bl
	goto P
R:
	u = t
	goto S
T:
	bn = Fn15974(m, u, b+12)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bp
	goto U
W:
	w = v
	goto X
Y:
	br = Fn15988(m, w, b+16)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		goto b
	}
	goto Z
ab:
	y = x
	goto ac
ad:
	bu = Fn15974(m, y, b+12)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bw
	goto ae
ag:
	f = z
	goto ah
ai:
	by = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if by != 5 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bB = Fn15761(m, l0, bz, bA)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		goto b
	}
	goto aj
al:
	B = A
	goto am
an:
	bE = Fn15974(m, B, b+12)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bG != 0 {
		goto aU
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bI & -2
aV:
	goto ao
aU:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bH | 1
	goto aV
aq:
	D = C
	goto ar
as:
	bK = Fn15974(m, D, b+12)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK == 0 {
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bM != 0 {
		goto aW
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bO & -3
aX:
	goto at
aW:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bN | 2
	goto aX
av:
	F = E
	goto aw
ax:
	bQ = Fn15974(m, F, b+12)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bS != 0 {
		goto aY
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bU & -5
aZ:
	goto ay
aY:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bT | 4
	goto aZ
aA:
	h = G
	goto aB
aC:
	bW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bW != 4 {
		goto b
	}
	if l1 == 0 {
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aK == 0 {
		goto q
	}
	H = l1
	aL = aK
a0:
	bX = Fn28015(m, 8549627, aL)
	a = m.M
	if bX == 0 {
		goto a1
	}
	aM = H + 20
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN != 0 {
		H = aM
		aL = aN
		goto a0
	}
q:
	i = 0
a2:
	if i != 0 {
		goto a3
	}
	aO = 0
a4:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b0
	goto aD
a1:
	i = H
	goto a2
a3:
	bY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bY != 4 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aO = bZ
	goto a4
}
func Fn15823(m *base.Module, l0 int32) {
	a := m.M
	var k, w, l, x, d, h, y, z, A, B, n, C, c, D, E, F int32
	var G, H, I, J, o, K, p, L, q, N, r, O, b, P, Q, i int32
	var R, S, T, U, V, W, e, X, Y, f, Z, aa, ab, s, ac, g int32
	var ad, ae, af, t, ag, u, ah, j, ai, aj, ak, v, al int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if k != 0 {
		goto b
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if l != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if d != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if n != 0 {
		goto h
	}
i:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if c != 0 {
		goto j
	}
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if o != 0 {
		goto l
	}
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if p != 0 {
		goto n
	}
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if q != 0 {
		goto p
	}
q:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if r != 0 {
		goto r
	}
s:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if b != 0 {
		goto t
	}
u:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if e != 0 {
		goto v
	}
w:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if f != 0 {
		goto x
	}
y:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if s != 0 {
		goto z
	}
A:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if g != 0 {
		goto B
	}
C:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if t != 0 {
		goto D
	}
E:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if u != 0 {
		goto F
	}
G:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if j != 0 {
		goto H
	}
I:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if v != 0 {
		goto J
	}
K:
	return
b:
	Fn16294(m, k)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
		goto c
	}
a:
	return
d:
	Fn16363(m, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	goto e
f:
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h != 0 {
		goto L
	}
M:
	Fn16527(m, h, 10141)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn16110(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15908(m, d, 8985304, 55)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	goto g
L:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 10140
	goto M
h:
	Fn16294(m, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	goto i
j:
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn15806(m, D, 9763)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn15801(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn16110(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15908(m, c, 8974262, 803)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	goto k
l:
	Fn16294(m, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	goto m
n:
	Fn16294(m, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	goto o
p:
	Fn16037(m, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	goto q
r:
	Fn16329(m, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto s
t:
	if b != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	goto u
N:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Q = P & 254
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Q)
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i != 0 {
		goto P
	}
Q:
	Fn16527(m, i, 10103)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15845(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn16110(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15908(m, b, 8980388, 583)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 10102
	goto Q
v:
	if e != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	goto w
R:
	Fn15806(m, e, 10302)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15801(m, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto S
x:
	if f != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	goto y
T:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn16323(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15908(m, f, 8973990, 137)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto U
z:
	Fn15908(m, s, 8986322, 27)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto A
B:
	if g != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	goto C
V:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn16110(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15908(m, g, 8985154, 296)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto W
D:
	Fn15908(m, t, 8986344, 30)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	goto E
F:
	Fn15908(m, u, 8986298, 44)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	goto G
H:
	ai = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn16110(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn15908(m, j, 8987353, 47)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	goto I
J:
	Fn16527(m, v, 10088)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	goto K
}
func Fn16321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, Y, c, d, Z, v, f, w, aa, x, ab, y, ac, i, b, ad int32
	var z, n, A, ae, B, af, ag, ah, ai, C, o, D, aj, E, F, ak int32
	var al, am, an, j, ao, G, p, H, ap, I, k, J, aq, ar, as, at int32
	var K, q, au, L, r, N, O, s, P, av, Q, R, S, aw, ax, ay int32
	var az, t, T, aA, aB, aC, U, l, V, aD, W, X, aE, aF, aG, g int32
	var h, aH, aI, u int32
	e = 0
	Y = m.G0
	c = Y - 16
	m.G0 = c
	if l1 == e {
		u = e
		goto d
	}
	d = Fn16514(m, 10328)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
i:
	if d != 0 {
		goto j
	}
k:
	if d == 0 {
		u = e
		goto d
	}
	v = l1 - 1
l:
	f = v + 1
	w = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if uint32(w) <= 127 {
		goto m
	}
	x = 0
n:
	if x != 0 {
		v = f
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ab == 0 {
		goto e
	}
	y = Fn15905(m, 24, 8986130, 418)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if y == 0 {
		goto f
	}
	i = f
	b = y
o:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch ad - 45 {
	case 0:
		goto p
	default:
		F = 0
	case 18:
		goto q
	}
r:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	al = ak&254 | F
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(al)
	am = Fn16316(m, l0, c+12, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		g = b
		h = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ao == 61 {
		goto s
	}
	k = 0
t:
	J = j + k
	aq = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	ar = Fn15868(m, aq)
	a = m.M
	as = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[136]))))
	at = Fn15868(m, as)
	a = m.M
	K = ar - at
	if K != 0 {
		r = K
		goto g
	}
	q = 0
	au = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if au == q {
		r = q
		goto g
	}
	L = k + 1
	if uint32(L) < 2 {
		k = L
		goto t
	}
	r = q
g:
	if r != 0 {
		goto u
	}
	N = j + 1
v:
	O = 1
	s = N + O
	P = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if uint32(P) <= 127 {
		goto w
	}
	Q = 0
x:
	if Q != 0 {
		N = s
		goto v
	}
	R = s
	S = O
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	aw = Fn16317(m, l0, c+12, b, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2
c:
	ay = Fn16524(m, d, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		g = b
		h = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if T != 44 {
		goto z
	}
	U = t
A:
	l = U + 1
	V = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if uint32(V) <= 127 {
		goto B
	}
	W = 0
C:
	if W != 0 {
		U = l
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	X = Fn15905(m, 24, 8986130, 418)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if X != 0 {
		i = l
		b = X
		goto o
	}
f:
	g = 0
	h = e
b:
	Fn15908(m, g, 8986130, 462)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if d != 0 {
		goto D
	}
E:
	Fn16527(m, d, 10331)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	u = h
d:
	m.G0 = c + 16
	return u
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 10329
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10330
	goto k
m:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[137]))))
	x = base.B2i32(8&aa != 0)
	goto n
e:
	aF = Fn16318(m, l0, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	g = 0
	h = aF
	goto b
q:
	C = i
F:
	o = C + 1
	D = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if uint32(D) <= 127 {
		goto G
	}
	E = 0
H:
	if E != 0 {
		C = o
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	F = 1
	goto r
p:
	z = i
I:
	n = z + 1
	A = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if uint32(A) <= 127 {
		goto J
	}
	B = 0
K:
	if B != 0 {
		z = n
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	ag = af & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	ah = Fn16316(m, l0, c+12, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto c
	}
	g = b
	h = e
	goto b
J:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[137]))))
	B = base.B2i32(8&ae != 0)
	goto K
G:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[137]))))
	E = base.B2i32(8&aj != 0)
	goto H
u:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	goto c
s:
	G = j
L:
	p = G + 1
	H = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if uint32(H) <= 127 {
		goto M
	}
	I = 0
N:
	if I != 0 {
		G = p
		goto L
	}
	R = p
	S = 0
	goto y
M:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[137]))))
	I = base.B2i32(8&ap != 0)
	goto N
w:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[137]))))
	Q = base.B2i32(8&av != 0)
	goto x
z:
	if T == 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn15027(m, 8986130, 455, 8399227)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	Fn15028(m, 55, 110, 8560041, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto f
B:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[137]))))
	W = base.B2i32(8&aD != 0)
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10330
	goto E
}
func Fn16504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, aN, b, aO, c, aP, e, aQ, f, aR, d, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, g, ba, bb int32
	var Z, bc, bd, be, j, bf, bg, bh, bi, bj, k, h, q, r, bk, aa int32
	var bl, s, l, ab, ac, ad, t, ae, af, u, v, ag, ah, w, x, ai int32
	var y, z, aj, A, B, ak, al, am, an, ao, ap, aq, ar, bm, C, as int32
	var at, D, au, E, F, av, G, H, aw, I, J, ax, ay, K, az, L int32
	var bn, aA, bo, bp, bq, br, aB, N, bs, O, bt, bu, bv, bw, bx, aC int32
	var P, by, Q, bz, bA, bB, bC, bD, bE, bF, n, bG, bH, bI, bJ, bK int32
	var bL, bM, aD, bN, R, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, aE, b0, b1, b2, b3, b4, aF, b5, aG, S, b6, o, aH, p, T int32
	var U, aI, aJ, b7, b8, V, W, X, aK, b9, ca, Y, cb, cc, aL, aM int32
	i = 0
	Fn14384(m, l3)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	b = Fn14386(m, l3)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	c = Fn14386(m, l3)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	e = Fn14386(m, l3)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	f = Fn14386(m, l3)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	d = Fn14386(m, l3)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT | 4
	aU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aU | 4
	aV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aV | 4
	aW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aW | 4
	aX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aX | 4
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a0 = Fn14450(m, b, aZ, 23346280)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		g = i
		goto c
	}
	a2 = Fn14450(m, c, aY, 23346280)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		g = i
		goto c
	}
	a4 = Fn14480(m, f, b, c, l3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		g = i
		goto c
	}
	a6 = Fn14464(m, d, b, c, l3)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		g = i
		goto c
	}
	a8 = Fn14396(m, e, 0, f, d, l3)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	g = base.B2i32(a8 != 0)
c:
	if g == 0 {
		goto b
	}
	if l2 != 0 {
		goto i
	}
j:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aB == 0 {
		goto k
	}
	O = aB
l:
	bt = *(*int32)(unsafe.Add(a, uint32(O)+16))
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = bt | 4
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bw = Fn14396(m, 0, bu, bv, b, l3)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aC == 0 {
		goto m
	}
	Q = aC
n:
	bz = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = bz | 4
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bC = Fn14396(m, 0, bA, bB, c, l3)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn14406(m, bE)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	n = Fn14408(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n
	if n == 0 {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bH | 4
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bL = Fn14463(m, bI, bJ, bK, l3)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		R = -1
		goto d
	}
	aD = 1
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = bN + aD
	aE = aD
o:
	Fn14413(m, b)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn14413(m, c)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn14413(m, e)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Fn14413(m, f)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn14413(m, d)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if l3 != 0 {
		goto p
	}
e:
	return aE
a:
	return 0
d:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn14406(m, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn14406(m, bQ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn14406(m, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn14406(m, bU)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn14406(m, bW)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn14406(m, bY)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	aE = R
	goto o
b:
	R = -1
	goto d
i:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn14406(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Z = Fn14410(m, l2)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Z
	if Z == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn14404(m, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	j = Fn14408(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	if j == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bg | 4
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bi = Fn14463(m, bh, l2, e, l3)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		goto b
	}
	k = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = q - 1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bk&4 != 0 {
		goto q
	}
	if q == 0 {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(bm+r<<2)))
	as = 0
	at = 16
	D = int32(uint32(C) >> (uint(at) % 32))
	if D != 0 {
		goto s
	}
	au = as
t:
	if D != 0 {
		goto u
	}
	E = C
v:
	F = int32(uint32(E) >> 8)
	if F != 0 {
		goto w
	}
	av = 0
x:
	if F != 0 {
		goto y
	}
	G = E
z:
	H = int32(uint32(G) >> 4)
	if H != 0 {
		goto A
	}
	aw = 0
B:
	if H != 0 {
		goto C
	}
	I = G
D:
	J = int32(uint32(I) >> 2)
	if J != 0 {
		goto E
	}
	ax = 0
F:
	if J != 0 {
		goto G
	}
	ay = I
H:
	K = r<<5 | base.B2i32(C != as) | au | av | aw | ax + base.B2i32(1 < uint32(ay))
f:
	if K <= l1>>1 {
		R = k
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if az == 0 {
		goto I
	}
	aA = az
J:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bq = Fn14480(m, aA, bo, bp, l3)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		goto b
	}
	goto j
q:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 0 < aa {
		goto K
	}
	aq = k
L:
	if q != 0 {
		goto M
	}
	ar = 0
N:
	K = ar
	goto f
K:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	s = bl
	l = r
	ab = k
	ac = aa
	ad = k
O:
	if l != 0 {
		goto P
	}
	t = -1
Q:
	ae = 0
	af = 16
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	v = int32(uint32(u) >> (uint(af) % 32))
	if v != 0 {
		goto R
	}
	ag = ae
S:
	ah = 0
	if v != 0 {
		goto T
	}
	w = u
U:
	x = int32(uint32(w) >> 8)
	if x != 0 {
		goto V
	}
	ai = ah
W:
	if x != 0 {
		goto X
	}
	y = w
Y:
	z = int32(uint32(y) >> 4)
	if z != 0 {
		goto Z
	}
	aj = 0
aa:
	if z != 0 {
		goto ab
	}
	A = y
ac:
	B = int32(uint32(A) >> 2)
	if B != 0 {
		goto ad
	}
	ak = 0
ae:
	if B != 0 {
		goto af
	}
	al = A
ag:
	if l != 0 {
		goto ah
	}
	am = ag | base.B2i32(u != ah) | ai | aj | ak + base.B2i32(1 < uint32(al))
ai:
	an = (t^-1)&32 + ab + am
	ao = 1
	ap = ac - ao
	if ap != 0 {
		s = s + 4
		l = l - ao
		ab = an
		ac = ap
		ad = t
		goto O
	}
	aq = an
	goto L
P:
	t = ad
	goto Q
R:
	ag = af
	goto S
T:
	w = v
	goto U
V:
	ai = 8
	goto W
X:
	y = x
	goto Y
Z:
	aj = 4
	goto aa
ab:
	A = z
	goto ac
ad:
	ak = 2
	goto ae
af:
	al = B
	goto ag
ah:
	am = ae
	goto ai
M:
	ar = aq
	goto N
r:
	K = 0
	goto f
s:
	au = at
	goto t
u:
	E = D
	goto v
w:
	av = 8
	goto x
y:
	G = F
	goto z
A:
	aw = 4
	goto B
C:
	I = H
	goto D
E:
	ax = 2
	goto F
G:
	ay = J
	goto H
I:
	L = Fn14407(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = L
	if L == 0 {
		goto b
	}
	aA = L
	goto J
k:
	N = Fn14408(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = N
	if N == 0 {
		goto b
	}
	O = N
	goto l
m:
	P = Fn14408(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = P
	if P == 0 {
		goto b
	}
	Q = P
	goto n
p:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if aF != 0 {
		goto aj
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	aG = b5 - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aG
	S = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	o = *(*int32)(unsafe.Add(a, uint32(b6+aG<<2)))
	if uint32(S) <= uint32(o) {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	p = S - o
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = aH - p
	T = 1
	U = (aH - T) & 15
	if p&T == 0 {
		V = p
		W = U
		goto h
	}
	aI = 1
	aJ = p - aI
	if U != 0 {
		V = aJ
		W = U - aI
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = b8
	V = aJ
	W = 15
h:
	if S == o+T {
		goto g
	}
	X = W
	aK = V
ak:
	if X == 0 {
		goto al
	}
	Y = X - 1
am:
	if Y != 0 {
		goto an
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cc
	aL = 15
ao:
	aM = aK - 2
	if aM != 0 {
		X = aL
		aK = aM
		goto ak
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = o
	goto e
aj:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = aF - 1
	goto e
al:
	b9 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ca
	Y = 15
	goto am
an:
	aL = Y - 1
	goto ao
}
func Fn16662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, B, C, D, f, E, F, b, G, d, H, I, w, h, o, J int32
	var K, L, c, x, N, i, O, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, y, ae, z, af, p, ag, g, ah, ai, aj int32
	var q, ak, al, am, an, ao, r, ap, j, aq, ar, as, s, at, t, au int32
	var av, aw, u, ax, ay, az, aA, v, A, k, l, n, aB, aC, aD int32
	e = 0
	if l2 == e {
		f = e
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B <= e {
		f = e
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C+0)))
	f = D
g:
	if f != 0 {
		goto h
	}
i:
	return 0
h:
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if E == 0 {
		goto j
	}
	p = Fn16819(m, l1, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if p == 0 {
		goto k
	}
	g = Fn14198(m, 23553236)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if g == 0 {
		goto l
	}
	al = Fn16524(m, g, p)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto m
	}
	j = Fn14198(m, 23555200)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if j == 0 {
		goto n
	}
	t = Fn14198(m, 23554644)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	if t == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = g
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	return j
d:
	Fn14193(m, k, 23555200)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn16622(m, n)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn16624(m, l)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto i
e:
	A = 0
	k = A
	l = A
	n = v
	goto d
b:
	Fn14193(m, d, 23555200)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn16605(m, l1, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	v = e
	goto e
j:
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = Fn16604(m, l1, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b == 0 {
		v = e
		goto e
	}
	d = Fn14198(m, 23555200)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	if b == 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	w = I
q:
	if 0 < w {
		goto r
	}
s:
	Fn16605(m, l1, b)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		return d
	}
a:
	return 0
p:
	w = -1
	goto q
r:
	h = 0
t:
	o = 0
	if b == o {
		c = o
		goto f
	}
	if h < 0 {
		c = o
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J <= h {
		c = o
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K+h<<2)))
	c = L
f:
	x = Fn16644(m, d, l1, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 < x {
		goto c
	}
	if x < 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = Fn28015(m, i, 8523877)
	a = m.M
	if O == 0 {
		goto u
	}
	S = Fn28015(m, i, 9080681)
	a = m.M
	if S == 0 {
		goto v
	}
	V = Fn28015(m, i, 8501694)
	a = m.M
	if V == 0 {
		goto w
	}
	Y = Fn28015(m, i, 8501735)
	a = m.M
	if Y == 0 {
		goto x
	}
	ab = Fn28015(m, i, 8501638)
	a = m.M
	if ab != 0 {
		goto c
	}
	ac = Fn16861(m, c, d+24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto b
	}
c:
	y = h + 1
	if b == 0 {
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	z = ae
z:
	if y < z {
		h = y
		goto t
	}
	goto s
u:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = Fn16645(m, d+4, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	goto c
v:
	T = Fn16861(m, c, d+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	goto c
w:
	W = Fn16861(m, c, d+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	goto c
x:
	Z = Fn16861(m, c, d+20)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto c
	}
	goto b
y:
	z = -1
	goto z
k:
	v = 0
	goto e
l:
	Fn15026(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn15027(m, 8987310, 645, 8630453)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 34, 524301, q, q)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	k = 0
	l = q
	n = p
	goto d
m:
	Fn15026(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn15027(m, 8987310, 649, 8630453)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 34, 524303, r, r)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	k = r
	l = g
	n = p
	goto d
n:
	Fn15026(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn15027(m, 8987310, 654, 8630453)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	s = 0
	Fn15028(m, 34, 524301, s, s)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	k = 0
	l = g
	n = s
	goto d
o:
	Fn15026(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn15027(m, 8987310, 658, 8630453)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 34, 524301, u, u)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	k = j
	l = g
	n = u
	goto d
}
func Fn16829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, X, d, Y, z, f, r, Z, aa, ab, g, v, ac, e, ad, ae int32
	var af, A, ag, s, h, ah, ai, B, aj, C, ak, al, D, am, E, F int32
	var t, an, ao, ap, aq, b, G, ar, H, i, w, u, as, at, au, j int32
	var I, av, J, x, aw, K, L, N, O, P, Q, ax, R, ay, az, aA int32
	var S, aB, aC, aD, T, c, aE, aF, aG, aH, aI, aJ, aK, k, l, n int32
	var o, aL, aM, U, aN, aO, aP, aQ, aR, aS, p, V, aT, W, aU, aV int32
	var aW, aX, y int32
	q = 0
	X = m.G0
	d = X - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	if l2 == q {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = Y
l:
	if z <= 0 {
		y = q
		goto g
	}
	f = q
m:
	r = 0
	if l2 == r {
		g = r
		goto d
	}
	if f < 0 {
		g = r
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Z <= f {
		g = r
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+f<<2)))
	g = ab
d:
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = Fn16859(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if e == 0 {
		goto n
	}
	s = 0
	h = d + 12
	if h == s {
		goto h
	}
	if e == 0 {
		goto h
	}
	if v != 0 {
		goto o
	}
h:
	Fn15026(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn15027(m, 8977975, 167, 9061272)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	B = 0
	Fn15028(m, 34, 107, B, B)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	p = 0
b:
	if p != 0 {
		goto p
	}
	Fn14151(m, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
q:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn14193(m, aV, 23562360)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	y = 0
g:
	m.G0 = d + 16
	return y
k:
	z = -1
	goto l
r:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = aX
	goto g
a:
	return 0
n:
	Fn15026(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15027(m, 8977975, 125, 8963706)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	A = 0
	Fn15028(m, 34, 131, A, A)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto q
o:
	C = Fn28022(m, v)
	a = m.M
	if 65 <= C {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if E != 0 {
		b = E
		goto i
	}
	F = 524301
	t = Fn14198(m, 23562360)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if t == 0 {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	ap = Fn14099(m, ao, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		b = t
		goto i
	}
	k = s
	l = t
	n = F
	o = 182
c:
	Fn15026(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn15027(m, 8977975, o, 9061272)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	U = 0
	Fn15028(m, 34, n, U, U)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn14193(m, k, 23562280)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if aP != 0 {
		goto j
	}
	Fn14193(m, l, 23562360)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
j:
	p = 0
	goto b
s:
	Fn15026(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn15027(m, 8977975, 173, 9061272)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	D = 0
	Fn15028(m, 34, 132, D, D)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	p = 0
	goto b
u:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn14151(m, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	p = 1
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if G == 0 {
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ar
w:
	if H <= 0 {
		goto e
	}
	i = s
x:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = 0
	if w == u {
		j = u
		goto f
	}
	if i < 0 {
		j = u
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if as <= i {
		j = u
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at+i<<2)))
	j = au
f:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	av = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = 256
	x = av & J
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x != aw&J {
		goto y
	}
	L = Fn14155(m, I, e)
	a = m.M
	if x != 0 {
		goto z
	}
	N = L
A:
	O = N
B:
	if O != 0 {
		goto C
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ay == 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn15027(m, 8977975, 188, 9061272)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	S = 0
	Fn15028(m, 34, 133, S, S)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if aC != 0 {
		goto j
	}
	Fn14193(m, b, 23562360)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	p = 0
	goto b
t:
	k = s
	l = 0
	n = F
	o = 178
	goto c
e:
	T = 524301
	c = Fn14198(m, 23562280)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if c == 0 {
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = Fn14148(m, aF, v, C)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		k = c
		l = b
		n = T
		o = 200
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aJ = Fn16524(m, aI, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto u
	}
	k = c
	l = b
	n = 524303
	o = 204
	goto c
v:
	H = -1
	goto w
y:
	if x != 0 {
		goto E
	}
	K = 1
F:
	O = K
	goto B
E:
	K = -1
	goto F
z:
	N = 0 - L
	goto A
C:
	P = i + 1
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Q == 0 {
		goto G
	}
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = ax
H:
	if P < R {
		i = P
		goto x
	}
	goto e
G:
	R = -1
	goto H
D:
	k = 0
	l = b
	n = T
	o = 195
	goto c
p:
	V = f + 1
	if l2 == 0 {
		goto I
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = aT
J:
	if W <= V {
		goto r
	}
	f = V
	goto m
I:
	W = -1
	goto J
}
func Fn17004(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, A, U, i, V, B, W, t, l, X, Y, Z, j, C, aa, e int32
	var u, n, ab, ac, ad, g, ae, af, ag, ah, D, ai, aj, E, v, F int32
	var ak, al, w, o, am, an, ao, h, ap, aq, ar, as, b, at, au, av int32
	var aw, G, k, p, ax, ay, az, c, aA, aB, H, aC, I, J, aD, K int32
	var aE, aF, aG, aH, aI, L, aJ, aK, aL, aM, aN, aO, N, x, O, q int32
	var y, z, r, aP, aQ, aR, s, P, aS, aT, aU, Q, R, aV, S, aW int32
	var aX, T, f int32
	_, _, _ = ap, au, aL
	d = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if A == 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	i = U
o:
	if d == 0 {
		goto b
	}
	if l1 <= 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if V&5 == 0 {
		goto b
	}
	if i <= l1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if B == 0 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(B)+20)))
	if W&5 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	l = 0
	if t == l {
		j = l
		goto d
	}
	if l1 < 0 {
		j = l
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	if X <= l1 {
		j = l
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+l1<<2)))
	j = Z
d:
	if j == 0 {
		goto b
	}
	C = Fn16975(m, l0, j, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if C < 0 {
		goto p
	}
	if C == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = l1 - 1
q:
	f = 1
c:
	return f
n:
	i = -1
	goto o
i:
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if R == 0 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aV
s:
	if S <= 0 {
		f = 1
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aW < 0 {
		goto t
	}
u:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if 0 <= aX {
		goto v
	}
	T = 3
w:
	return T
j:
	if y == 0 {
		goto x
	}
	P = y
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 28
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = P
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aT = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto z
	}
	Q = 2
A:
	return Q
k:
	*(*int32)(unsafe.Add(a, uint32(N))) = x
	q = x
	y = O
	goto j
e:
	Fn16595(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	return 3
b:
	if l1 < i {
		goto B
	}
	F = 3
	if l1 != i {
		f = F
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+22)))
	if al&8 == 0 {
		f = F
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	o = 0
	if w == o {
		h = o
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if am <= o {
		h = o
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an+0)))
	h = ao
l:
	ap = Fn15030(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)+40))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	b = m.T0[as].(func(*base.Module, int32, int32) int32)(m, l0, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn15031(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if b == 0 {
		goto C
	}
	if b == 0 {
		goto D
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	G = aw
E:
	if G <= 0 {
		goto e
	}
	k = 0
F:
	p = 0
	if b == p {
		c = p
		goto f
	}
	if k < 0 {
		c = p
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if ax <= k {
		c = p
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay+k<<2)))
	c = az
f:
	aA = Fn16895(m, c, h)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto G
	}
	if c == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = J + 1
	Fn16595(m, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if base.B2i32(0 < J) == 0 {
		f = -1
		goto c
	}
	K = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+28))
	aG = Fn16953(m, c, aF, K)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 2 {
		goto H
	}
	Fn17095(m, c)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		N = l0 + 96
		x = K
		O = h
		goto k
	}
a:
	return 0
p:
	return -1
m:
	if d != 0 {
		goto i
	}
	goto q
H:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aL = Fn16530(m, aK, 0, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn17095(m, h)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	goto m
I:
	L = l0 + 96
	if 0 <= e {
		N = L
		x = e
		O = g
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	q = aJ
	y = g
	goto j
B:
	e = l1
J:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	n = 0
	if u == n {
		g = n
		goto g
	}
	if e < 0 {
		g = n
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if ab <= e {
		g = n
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+e<<2)))
	g = ad
g:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	ag = Fn16953(m, g, af, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	switch ag - 1 {
	case 0:
		goto m
	case 1:
		goto I
	default:
	}
	D = e + 1
	if i != D {
		e = D
		goto J
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	E = aj & 524288
	if E != 0 {
		goto K
	}
	v = 3
L:
	if d == 0 {
		f = v
		goto c
	}
	if E == 0 {
		f = v
		goto c
	}
	goto i
K:
	v = 1
	goto L
C:
	return -1
D:
	G = -1
	goto E
G:
	H = k + 1
	if b == 0 {
		goto M
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	I = aC
N:
	if H < I {
		k = H
		goto F
	}
	goto e
M:
	I = -1
	goto N
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	r = 0
	if z == r {
		s = r
		goto h
	}
	if q < 0 {
		s = r
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if aP <= q {
		s = r
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+q<<2)))
	s = aR
h:
	P = s
	goto y
z:
	Q = 3
	goto A
r:
	S = -1
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l1
	goto u
v:
	T = 1
	goto w
}
func Fn17294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, G, j, H, I, J, K, L, N, l, s, t, O, P, Q, R int32
	var S, T, u, U, V, W, d, n, X, c, Y, Z, aa, v, o, f int32
	var e, w, ab, b, ac, ad, ae, h, k, x, y, af, z, ag, A, ah int32
	var ai, p, q, r, B, aj, ak, C, D, E, g, i, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF int64
	F = m.G0
	m.G0 = F - 32
	G = m.G0
	if G < 0 {
		goto d
	}
	j = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+780)))
	if H&1 == j {
		g = j
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+776))
	switch I {
	case 0, 3:
		g = j
		goto b
	case 1:
		goto e
	default:
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+788))
	if l != 0 {
		goto g
	}
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	if u != 0 {
		goto i
	}
j:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if W&2 != 0 {
		goto k
	}
	o = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if f == o {
		g = o
		goto b
	}
	e = l0 + 624
	w = l0 + 796
	ab = m.G0
	b = ab - 16
	m.G0 = b
	if 4294967280 <= uint32(f-17) {
		goto l
	}
	E = -1
m:
	m.G0 = b + 16
	if E != 0 {
		g = o
		goto b
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+776)) = 3
	g = 1
b:
	i = g
c:
	al = m.G0
	m.G0 = al + 32
	return i
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	L = Fn17282(m, l0+624, l0+32, J, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 1 {
		g = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+776)) = 2
	goto f
a:
	return 0
g:
	s = l0 + 624
	t = l0 + 812
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if O&2 != 0 {
		goto o
	}
	R = Fn17285(m, s, t, l1, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		i = 0
		goto c
	}
p:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+788))
	*(*int32)(unsafe.Add(a, uint32(l2))) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+788)) = 0
	goto h
o:
	P = Fn17284(m, s, t, l1, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto p
	}
	i = 0
	goto c
i:
	U = Fn17283(m, l0+624, l0+828, u)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 1 {
		*(*int32)(unsafe.Add(a, uint32(l0)+792)) = 0
		goto j
	}
	i = 0
	goto c
k:
	d = l0 + 624
	n = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	X = m.G0
	c = X - 16
	m.G0 = c
	if 4294967280 <= uint32(n-17) {
		goto q
	}
	v = -1
r:
	m.G0 = c + 16
	if 0 < v {
		goto n
	}
	i = 0
	goto c
q:
	am = *(*int64)(unsafe.Add(a, uint32(d)+48))
	an = *(*int64)(unsafe.Add(a, uint32(d)+120))
	ao = *(*int64)(unsafe.Add(a, uint32(d)+136))
	*(*int64)(unsafe.Add(a, uint32(c))) = am ^ (an ^ ao)
	ap = *(*int64)(unsafe.Add(a, uint32(d)+56))
	aq = *(*int64)(unsafe.Add(a, uint32(d)+128))
	ar = *(*int64)(unsafe.Add(a, uint32(d)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ap ^ (aq ^ ar)
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	m.T0[Z].(func(*base.Module, int32, int32, int32))(m, c, c, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(d)+104))
	at = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = as ^ at
	au = *(*int64)(unsafe.Add(a, uint32(d)+112))
	av = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = au ^ av
	if n != 0 {
		goto s
	}
t:
	v = 1
	goto r
s:
	base.MemoryCopy(m, l0+796, c, n)
	goto t
l:
	aw = *(*int64)(unsafe.Add(a, uint32(e)+48))
	ax = *(*int64)(unsafe.Add(a, uint32(e)+120))
	ay = *(*int64)(unsafe.Add(a, uint32(e)+136))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw ^ (ax ^ ay)
	az = *(*int64)(unsafe.Add(a, uint32(e)+56))
	aA = *(*int64)(unsafe.Add(a, uint32(e)+128))
	aB = *(*int64)(unsafe.Add(a, uint32(e)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az ^ (aA ^ aB)
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	m.T0[ad].(func(*base.Module, int32, int32, int32))(m, b, b, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(e)+104))
	aD = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC ^ aD
	aE = *(*int64)(unsafe.Add(a, uint32(e)+112))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE ^ aF
	h = 0
	if f == h {
		goto u
	}
	if f != 1 {
		goto v
	}
	r = h
	B = h
w:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(w+r))))
	C = B | (aj ^ ak)
x:
	D = C
y:
	E = D
	goto m
u:
	D = 0
	goto y
v:
	k = h
	x = h
z:
	y = b + k
	af = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	z = w + k
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	A = 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(y+A))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(z+A))))
	p = x | (af ^ ag) | (ah ^ ai)
	q = k + 2
	if f&-2 != q {
		k = q
		x = p
		goto z
	}
	if f&1 == 0 {
		C = p
		goto x
	}
	r = q
	B = p
	goto w
}
func Fn17515(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, j, k, e, w, x, y, g, h, l, z, F, G, n, K, o int32
	var c, b, L, f, N, d, O, P, A, p, q, i, H, Q, r, R int32
	var S, T, U, B, s, V, t, W, X, Y, Z, C, D, aa, u, ab int32
	var ac, ad, ae, E, I, J int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = 16
	k = -16711936
	e = 8
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 0
	h = int32(uint32((v^base.I32_rotr(v, j))&k)>>(uint(e)%32)) ^ base.I32_rotr(v, e) ^ -1301273892
	l = int32(uint32((w^base.I32_rotr(w, j))&k)>>(uint(e)%32)) ^ base.I32_rotr(w, e) ^ 1736282519
	z = int32(uint32((x^base.I32_rotr(x, j))&k)>>(uint(e)%32)) ^ base.I32_rotr(x, e) ^ 1453994832
	F = int32(uint32((y^base.I32_rotr(y, j))&k)>>(uint(e)%32)) ^ base.I32_rotr(y, e) ^ -1548633402
	G = -4
	for {
		n = g + l1
		K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
		o = h ^ K ^ l ^ z
		c = 16
		b = 255
		L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(c)%32))&b)+uint32(_consts[139]))))
		f = 24
		N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(f)%32)))+uint32(_consts[139]))))
		d = 8
		O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(d)%32))&b)+uint32(_consts[139]))))
		P = int32(*(*uint8)(unsafe.Add(a, uint32(o&b)+uint32(_consts[139]))))
		A = L<<(uint(c)%32) | N<<(uint(f)%32) | O<<(uint(d)%32) | P
		p = 13
		q = 23
		i = F ^ base.I32_rotl(A, p) ^ base.I32_rotl(A, q) ^ A
		*(*int32)(unsafe.Add(a, uint32(n))) = i
		H = 4
		Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
		r = h ^ Q ^ l ^ i
		R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(c)%32))&b)+uint32(_consts[139]))))
		S = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(f)%32)))+uint32(_consts[139]))))
		T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(d)%32))&b)+uint32(_consts[139]))))
		U = int32(*(*uint8)(unsafe.Add(a, uint32(r&b)+uint32(_consts[139]))))
		B = R<<(uint(c)%32) | S<<(uint(f)%32) | T<<(uint(d)%32) | U
		s = base.I32_rotl(B, p) ^ base.I32_rotl(B, q) ^ z ^ B
		*(*int32)(unsafe.Add(a, uint32(n+H))) = s
		V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[141])))
		t = h ^ V ^ i ^ s
		W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(c)%32))&b)+uint32(_consts[139]))))
		X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(f)%32)))+uint32(_consts[139]))))
		Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(d)%32))&b)+uint32(_consts[139]))))
		Z = int32(*(*uint8)(unsafe.Add(a, uint32(t&b)+uint32(_consts[139]))))
		C = W<<(uint(c)%32) | X<<(uint(f)%32) | Y<<(uint(d)%32) | Z
		D = base.I32_rotl(C, p) ^ base.I32_rotl(C, q) ^ l ^ C
		*(*int32)(unsafe.Add(a, uint32(n+d))) = D
		aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[142])))
		u = i ^ aa ^ s ^ D
		ab = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(c)%32))&b)+uint32(_consts[139]))))
		ac = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(f)%32)))+uint32(_consts[139]))))
		ad = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(d)%32))&b)+uint32(_consts[139]))))
		ae = int32(*(*uint8)(unsafe.Add(a, uint32(u&b)+uint32(_consts[139]))))
		E = ab<<(uint(c)%32) | ac<<(uint(f)%32) | ad<<(uint(d)%32) | ae
		I = base.I32_rotl(E, p) ^ base.I32_rotl(E, q) ^ h ^ E
		*(*int32)(unsafe.Add(a, uint32(n+12))) = I
		J = G + H
		if uint32(J) < 28 {
			g = g + c
			h = I
			l = D
			z = s
			F = i
			G = J
			continue
		}
		break
		break
	}
	return
}
func Fn18756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, u, b, v, e, w, l, x, y, z, A, B, C, D, E, F int32
	var G, H, n, k, I, J, c, K, L, N, O, P, Q, R, S, h int32
	var T, U, V, o, W, X, Y, p, Z, aa, ab, q, ac, g, ad, ae int32
	var f, af, r, ag, ah, s, ai, aj, ak, al, am, an, t, ao, ap, aq int32
	var ar, i, as, d int32
	j = 0
	u = m.G0
	b = u - 288
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 1 {
		goto g
	}
	Fn15026(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15027(m, 8981671, 774, 8790456)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 57, 125, q, q)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = -2
b:
	m.G0 = b + 288
	return d
e:
	g = 0
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = Fn14891(m, ad, ae, 4, b+144, 133, g)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if f == 0 {
		i = g
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = Fn14891(m, ag, ah, 4, b, 133, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if s == 0 {
		i = g
		goto d
	}
	if f == s {
		goto h
	}
i:
	Fn15026(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn15027(m, 8981671, 681, 8631504)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn15028(m, 57, 158, 8410030, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn14824(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = g
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l1 == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l4)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(y) < uint32(z) {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(D) < uint32(E) {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = Fn14850(m, I, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	O = Fn14840(m, c, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	if k == 0 {
		goto f
	}
	if n == 0 {
		goto f
	}
	Q = Fn14829(m, c, k, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q <= 0 {
		goto c
	}
	goto e
j:
	if l2|l4 == 0 {
		d = j
		goto b
	}
	if l2 != 0 {
		goto m
	}
n:
	l = 1
	if l4 == 0 {
		d = l
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l4))) = x
	d = l
	goto b
m:
	w = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	goto n
k:
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8981671, 661, 8631504)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15028(m, 57, 142, 8712320, 0)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		d = j
		goto b
	}
a:
	return 0
l:
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8981671, 665, 8631504)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15028(m, 57, 142, 8712341, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = j
	goto b
c:
	Fn14824(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = 0
	Fn14824(m, p)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = p
	goto b
f:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = *(*int32)(unsafe.Add(a, uint32(S)+28))
	if 66 < uint32(h) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = Fn16356(m, T, b+144, h, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U <= 0 {
		goto c
	}
	o = Fn14829(m, c, b+144, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if k != b+144 {
		goto o
	}
	if 0 < o {
		goto e
	}
	goto c
o:
	Fn15911(m, b+144, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 < o {
		goto e
	}
	goto c
d:
	Fn14824(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = i
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = Fn18757(m, l0, l3, c, t, ao, t, b+144, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		i = g
		goto d
	}
	if f != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ar
	i = 1
	goto d
h:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if f == aj {
		goto p
	}
	goto i
q:
	base.MemoryCopy(m, l1, b+144, f)
	goto r
}
func Fn20255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, f, z, j, k, l, A, B, C, n, D, E, F, d, G int32
	var H, I, J, K, g, L, N, O, h, P, o, Q, R, i, S, p int32
	var T, q, U, V, W, X, c, Y, e, r, Z, aa, ab, ac, s, ad int32
	var b, ae, af int32
	var t, u, v, w int64
	_ = N
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if x <= l1 {
		goto e
	}
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if A == 2 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+52))
	c = m.T0[X].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, q, l1, 32768, U, V+l1<<2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if c == 0 {
		goto h
	}
	if c&255 != 8 {
		b = c
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+46)))
	ac = ab | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+46)) = uint8(ac)
	if c != 8 {
		goto i
	}
	s = 0
j:
	b = s
a:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	af = *(*int32)(unsafe.Add(a, uint32(ae+l1<<2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = af
	return b
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = Fn19932(m, y, base.I64_extend_i32_u(l1<<2+4))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if f == 0 {
		goto k
	}
	j = l1 + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = (j - k) << 2
	if l != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	goto f
b:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	return 7
l:
	base.MemoryFill(m, f+k<<2, int32(0), l)
	goto m
c:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(ad+l1<<2))) = 0
	b = 7
	goto a
g:
	B = *(*int32)(unsafe.Add(a, _consts[143]))
	if B != 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, _consts[145]))
	i = m.T0[R].(func(*base.Module, int32) int32)(m, 32768)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if i == 0 {
		goto c
	}
	p = 0
	base.MemoryFill(m, i, p, int32(32768))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(T+l1<<2))) = i
	b = p
	goto a
n:
	C = *(*int32)(unsafe.Add(a, _consts[144]))
	n = m.T0[C].(func(*base.Module, int32) int32)(m, 32768)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[146]))
	if uint32(E) <= 32767 {
		goto o
	}
p:
	t = *(*int64)(unsafe.Add(a, _consts[147]))
	if t <= 0 {
		goto d
	}
	u = base.I64_extend_i32_s(n)
	v = int64(*(*uint32)(unsafe.Add(a, _consts[148])))
	if t-u <= v {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[149])) = 0
d:
	F = *(*int32)(unsafe.Add(a, _consts[145]))
	d = m.T0[F].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[150]))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[148]))
	g = I + K
	*(*int32)(unsafe.Add(a, _consts[148])) = g
	L = *(*int32)(unsafe.Add(a, _consts[151]))
	if uint32(L) < uint32(g) {
		goto r
	}
s:
	N = 25704452
	O = *(*int32)(unsafe.Add(a, _consts[152]))
	h = O + 1
	*(*int32)(unsafe.Add(a, _consts[152])) = h
	P = *(*int32)(unsafe.Add(a, _consts[153]))
	if uint32(P) < uint32(h) {
		goto t
	}
u:
	o = 0
	base.MemoryFill(m, d, o, int32(32768))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(Q+l1<<2))) = d
	b = o
	goto a
o:
	*(*int32)(unsafe.Add(a, _consts[146])) = 32768
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[149])) = 1
	w = *(*int64)(unsafe.Add(a, _consts[154]))
	if w == 0 {
		goto d
	}
	if v < w-u {
		goto d
	}
	goto c
r:
	*(*int32)(unsafe.Add(a, _consts[151])) = g
	goto s
t:
	*(*int32)(unsafe.Add(a, _consts[153])) = h
	goto u
h:
	e = 0
	if l1 == e {
		b = e
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[155]))
	if r == 0 {
		b = e
		goto a
	}
	Z = m.T0[r].(func(*base.Module, int32) int32)(m, 600)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z == 0 {
		b = e
		goto a
	}
	b = 7
	goto a
i:
	s = c
	goto j
}
func Fn20260(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, b, A, c, B, g, C, D, E, f, F, G, H, I, J, h int32
	var K, i, j, L, k, l, N, n, o, O, p, q, P, Q, R, r int32
	var d, s, e int32
	var S, T, U, V, W, X, t, u, v, w, x, y, Y, Z, aa, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, at, au, av int64
	z = m.G0
	b = z - 96
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(a, uint32(A)))
	S = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if B != 2 {
		goto b
	}
c:
	t = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = t
	u = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = u
	v = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = v
	w = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(b+16))) = w
	x = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b+8))) = x
	y = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	f = 1
	Y = *(*int64)(unsafe.Add(a, uint32(b)+48))
	Z = *(*int64)(unsafe.Add(a, uint32(b+56)))
	aa = *(*int64)(unsafe.Add(a, uint32(b - -64)))
	ab = *(*int64)(unsafe.Add(a, uint32(b+72)))
	ac = *(*int64)(unsafe.Add(a, uint32(b+80)))
	ad = *(*int64)(unsafe.Add(a, uint32(b+88)))
	if y^Y|(x^Z)|(w^aa|(v^ab))|(u^ac|(t^ad)) != 0 {
		e = f
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if F == 0 {
		e = f
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	i = h + K
	j = J + (h + i)
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = j + (L + i)
	l = I + (j + k)
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	n = l + (N + k)
	o = H + (l + n)
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	p = o + (O + n)
	q = G + (o + p)
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q != P {
		e = f
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q != R+p+q {
		e = f
		goto a
	}
	r = 0
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	af = *(*int64)(unsafe.Add(a, uint32(b)+48))
	ag = *(*int64)(unsafe.Add(a, uint32(l0+60)))
	ah = *(*int64)(unsafe.Add(a, uint32(b+56)))
	ai = *(*int64)(unsafe.Add(a, uint32(l0+68)))
	aj = *(*int64)(unsafe.Add(a, uint32(b - -64)))
	ak = *(*int64)(unsafe.Add(a, uint32(l0+76)))
	al = *(*int64)(unsafe.Add(a, uint32(b+72)))
	am = *(*int64)(unsafe.Add(a, uint32(l0+84)))
	an = *(*int64)(unsafe.Add(a, uint32(b+80)))
	ao = *(*int64)(unsafe.Add(a, uint32(l0+92)))
	ap = *(*int64)(unsafe.Add(a, uint32(b+88)))
	if ae^af|(ag^ah)|(ai^aj|(ak^al))|(am^an|(ao^ap)) == 0 {
		e = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	d = l0 + 52
	aq = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(d))) = av
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+66)))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = (s<<16 | s) & 130560
	e = r
a:
	m.G0 = b + 96
	return e
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+60))
	m.T0[D].(func(*base.Module, int32))(m, g)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto c
	}
	return 0
}
func Fn20456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var V, b, c, d, f, e, F, G, r, s, t, u, H, I, k, v int32
	var J, w, K, j, g, L, N, l, n, O, o, x, y, z, P, Q int32
	var p, A, R, B, S, h, i, T, U, W, C, D, q, X, Y, E int32
	V = m.G0
	b = V - 16
	m.G0 = b
	c = l0
	d = l1
	f = l3
	e = l4
f:
	if d == 0 {
		goto g
	}
	G = 0
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if base.B2i32(l2 == G)&base.B2i32(r == 92) == G {
		goto h
	}
	N = Fn20461(m, c, d, b+12)
	a = m.M
	l = c + N
	n = d - N
c:
	if e != 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = base.B2i32(Y == 0)
d:
	m.G0 = b + 16
	return E
j:
	E = 1
	goto d
g:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	l = c
	n = F
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	if !(192 <= uint32(r)) {
		L = 1
		l = c + L
		n = d - L
		goto c
	}
	s = 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(t) < 192 {
		j = t
		g = s
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[156]))))
	if d < 2 {
		j = u
		g = s
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if H&192 != 128 {
		j = u
		g = s
		goto a
	}
	I = 4
	if I <= d {
		goto k
	}
	k = d
l:
	v = H&63 | u<<6
	if d == 2 {
		j = v
		g = k
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if J&192 != 128 {
		goto m
	}
	w = J&63 | v<<6
	if d == 3 {
		j = w
		g = k
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if K&192 != 128 {
		goto n
	}
	j = K&63 | w<<6
	g = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	l = c + g
	n = d - g
	goto c
k:
	k = I
	goto l
m:
	j = v
	g = 2
	goto a
n:
	j = w
	g = 3
	goto a
o:
	if q != 0 {
		c = l
		d = n
		f = C
		e = D
		goto f
	}
	goto j
i:
	O = 0
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(l5 == O)&base.B2i32(o == 92) == O {
		goto p
	}
	U = Fn20461(m, f, e, b+8)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = f + U
	D = e - U
	q = W
e:
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if X == q {
		goto o
	}
	E = 0
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if !(192 <= uint32(o)) {
		T = 1
		C = f + T
		D = e - T
		q = o
		goto e
	}
	x = 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(y) < 192 {
		h = y
		i = x
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[156]))))
	if e < 2 {
		h = z
		i = x
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if P&192 != 128 {
		h = z
		i = x
		goto b
	}
	Q = 4
	if Q <= e {
		goto q
	}
	p = e
r:
	A = P&63 | z<<6
	if e == 2 {
		h = A
		i = p
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if R&192 != 128 {
		goto s
	}
	B = R&63 | A<<6
	if e == 3 {
		h = B
		i = p
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if S&192 != 128 {
		goto t
	}
	h = S&63 | B<<6
	i = p
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	C = f + i
	D = e - i
	q = h
	goto e
q:
	p = Q
	goto r
s:
	h = A
	i = 2
	goto b
t:
	h = B
	i = 3
	goto b
}
func Fn20469(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, s, t, b, u, v, d, w, j, k int64
	var x, y, z, i, c, A, B, C, D, E, F, G, H, I, l, n int32
	var J, K, L, e, o, p, N, O, P, Q, f, R, S, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, q, r, ae, af, ag, ah, ai, g int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	_, _, _, _, _ = V, X, af, an, ap
	h = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if uint64(s) <= uint64(h) {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(y+base.I32_wrap_i64(h)))) = uint8(z)
g:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if i == 0 {
		goto h
	}
	if i&1 != 0 {
		goto i
	}
	if i&6 != 2 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = r
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	af = Fn19988(m, ae, 9070346, -1, r, -1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ah != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = ai - 8
	k = *(*int64)(unsafe.Add(a, uint32(g)))
	if 2 <= uint64(k) {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, _consts[143]))
	if aj != 0 {
		goto k
	}
l:
	ar = *(*int32)(unsafe.Add(a, _consts[157]))
	m.T0[ar].(func(*base.Module, int32))(m, g)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
d:
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(at)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + 26
	return
f:
	Fn20471(m, l0, 0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto g
	}
a:
	return
h:
	t = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	b = t - 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if B&16 != 0 {
		goto m
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if D != 0 {
		goto n
	}
	if l1 == 0 {
		e = c
		d = b
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	if G != 0 {
		e = c
		d = b
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H == 0 {
		e = c
		d = b
		goto c
	}
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+36)) = uint8(I)
	*(*uint32)(unsafe.Add(a, uint32(l1)+20)) = uint32(b)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l
	n = l - 8
	u = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(n))) = u + 1
	J = Fn20475(m, l2, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 7 {
		goto o
	}
	v = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = L
	d = v
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = o - 8
	w = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(p))) = w + 1
	Fn20071(m, e, o, d, 14053, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
m:
	Fn20474(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
n:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn20071(m, c, E, b, -1, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
o:
	Fn20064(m, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if P != 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = Q - 8
	j = *(*int64)(unsafe.Add(a, uint32(f)))
	if 2 <= uint64(j) {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, _consts[143]))
	if R != 0 {
		goto q
	}
r:
	Z = *(*int32)(unsafe.Add(a, _consts[157]))
	m.T0[Z].(func(*base.Module, int32))(m, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + 26
	return
p:
	*(*int64)(unsafe.Add(a, uint32(f))) = j - 1
	goto e
q:
	S = *(*int32)(unsafe.Add(a, _consts[150]))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 25704416
	W = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = W - T
	X = 25704452
	Y = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = Y - 1
	goto r
i:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn20064(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(g))) = k - 1
	goto d
k:
	ak = *(*int32)(unsafe.Add(a, _consts[150]))
	al = m.T0[ak].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 25704416
	ao = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = ao - al
	ap = 25704452
	aq = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = aq - 1
	goto l
}
func Fn20751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, i, n, o, f, s, t, u, v, w, x, e, y, j int32
	var z, h, A, d, B, C, D, k, E, c, F, G, H, I, p, J int32
	var K int32
	var l, g, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad int64
	_, _ = w, J
	q = m.G0
	b = q - 96
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	if r != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l1+l2<<4+8)))
	if n != 0 {
		goto f
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if v != 0 {
		goto b
	}
	e = 0
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if y != 114 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j == 0 {
		goto h
	}
	z = Fn28022(m, j)
	a = m.M
	h = z & 1073741823
	if h == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn19943(m, A, base.I64_extend_i32_u(h+53))
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	C = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+34)) = uint16(C)
	D = 114
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(D)
	k = d + 52
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	if h != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(h+k))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8704
	c = d
c:
	F = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	L = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	G = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = G
	S = *(*int64)(unsafe.Add(a, uint32(l3)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l3)+48)) = H
	Y = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ad
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+7)))
	if I&1 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if p == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = l3
e:
	J = Fn20582(m, l0, 14129, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
m:
	w = Fn20528(m, b - -64, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = f
	goto d
f:
	o = 0
	f = Fn20565(m, i, n, o, o)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if t != 0 {
		goto n
	}
	if l4 <= 0 {
		e = f
		goto d
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 14157
	if f != 0 {
		goto m
	}
	e = 0
	goto d
a:
	return
n:
	if f == 0 {
		goto b
	}
	Fn19924(m, i, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
g:
	c = e
	goto c
h:
	c = e
	goto c
i:
	c = e
	goto c
j:
	c = e
	goto c
k:
	base.MemoryCopy(m, k, j, h)
	goto l
}
func Fn20808(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, h, z, A, B, C, i, j, D, c, E, k, l, F, G int32
	var H, I, d, J, e, f, n, K, o, L, N, O, g, P, p, q int32
	var Q, R, S, r, T, U, V, s, W, t, u, X, Y, Z, aa, v int32
	var ab, w, ac, ad, ae, af, ag, x, ah, ai, aj, ak int32
	_ = aj
	y = m.G0
	b = y - 176
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+64)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+172)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4294967296000000100
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = B
	i = 48
	j = z + A*i + 8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b + i
	Fn19939(m, b+152, 9260349, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if E&1 != 0 {
		goto f
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c)+46)))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if uint32(J) <= uint32(d) {
		goto b
	}
	e = d
	f = d << 1
g:
	n = *(*int32)(unsafe.Add(a, uint32(c)+32))
	K = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(K+f))))
	switch o - 65534 {
	case 0:
		g = 9139997
		goto d
	case 1:
		goto h
	default:
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)+12))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N+base.I32_extend16_s(o)*12)))
	g = O
d:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c)+46)))
	if uint32(e) <= uint32(P) {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+168))
	q = p + 5
	Q = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if uint32(Q) <= uint32(q) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = q
	S = *(*int32)(unsafe.Add(a, uint32(b)+156))
	r = S + p
	T = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(T)
	U = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, uint32(r))) = U
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn19939(m, b+152, 9139187, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = e + 1
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if uint32(s) < uint32(W) {
		e = s
		f = f + 2
		goto g
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+168))
	u = t + 1
	X = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if uint32(X) <= uint32(u) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = u
	Z = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aa = 41
	*(*uint8)(unsafe.Add(a, uint32(Z+t))) = uint8(aa)
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if v == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+168))
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(v+ab))) = uint8(w)
	ac = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ac == w {
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+173)))
	if ad&4 != 0 {
		goto c
	}
	ae = Fn19946(m, b+152)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	x = ae
l:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+108))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	aj = Fn20544(m, h, 190, ah, ai, 0, x, -7)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		m.G0 = b + 176
		return
	}
a:
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(k)+32)))
	if 0 <= l {
		goto m
	}
	Fn19939(m, b+152, 9139237, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
m:
	F = *(*int32)(unsafe.Add(a, uint32(k)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F+l*12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	Fn19939(m, b+152, 9139187, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
h:
	g = 8890828
	goto d
i:
	Fn19934(m, b+152, 9296553, 5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto e
j:
	Fn19934(m, b+152, 9260179, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto k
c:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+156))
	x = ag
	goto l
}
func Fn20835(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, I, h, b, d, j, c, f, k, J, K, L, N, O, v, w int32
	var P, Q, R, S, T, U, V, l, i, n, x, W, X, Y, y, o int32
	var e, Z, z, A, p, aa, B, q, r, s, ab, ac, ad, C, D, E int32
	var ae, F, G, af int32
	var t, g, ag, H int64
	u = 0
	I = m.G0
	h = I - 16
	m.G0 = h
	b = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(d)+128))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if u < c {
		goto j
	}
k:
	t = base.I64_extend_i32_s(c)
	if t&(t-1) != 0 {
		goto a
	}
	if c != 0 {
		goto l
	}
	g = 20
m:
	if b == 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(R) <= uint32(b) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(S) <= uint32(b) {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if uint32(b) < uint32(T) {
		goto b
	}
	ag = int64(*(*uint16)(unsafe.Add(a, uint32(d)+310)))
	if uint64(g) <= uint64(ag) {
		goto a
	}
b:
	U = Fn19944(m, d, b, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto e
	}
	l = U
p:
	if l != 0 {
		i = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = b
c:
	m.G0 = h + 16
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = l1
	if G&255 == 168 {
		goto q
	}
r:
	*(*uint16)(unsafe.Add(a, uint32(l2)+34)) = uint16(F)
	goto c
j:
	f = b + 12
	k = u
s:
	J = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if J == l2 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(f-4)))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if K != L {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	O = int32(*(*int16)(unsafe.Add(a, uint32(l2)+32)))
	if N != O {
		goto h
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if v != 179 {
		F = k
		G = v
		goto g
	}
h:
	w = k + 1
	if c != w {
		f = f + 20
		k = w
		goto s
	}
	goto k
f:
	n = i + c*20
	x = 0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = x
	H = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(n))) = H
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = i
	W = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = W + 1
	if c < x {
		goto c
	}
	if j < c {
		goto t
	}
	y = i
	o = c
u:
	e = y + o*20
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	z = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	A = int32(*(*int16)(unsafe.Add(a, uint32(l2)+32)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	p = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if p == 0 {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aa == 179 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if B <= 0 {
		goto d
	}
	q = p + 8
	r = 0
v:
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ab != 168 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if ac != z {
		goto i
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(s)+32)))
	if ad == A&65535 {
		E = r
		goto w
	}
i:
	C = r + 1
	if B != C {
		q = q + 16
		r = C
		goto v
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = D + 1
	E = D
w:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	F = o
	G = ae
	goto g
a:
	i = b
	goto f
l:
	g = t * 40
	goto m
n:
	P = Fn19943(m, d, g)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		l = P
		goto p
	}
e:
	return
o:
	if uint64(g) < 129 {
		goto a
	}
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	Fn19984(m, l0, 8528392, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	y = Y
	o = j
	goto u
q:
	af = 170
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(af)
	goto r
}
func Fn21106(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, w, x, c, y int64
	var z, g, A, i, e, j, B, C, p, h, D, E, F, G, H, q int32
	var d, r, I, s, J, K, k, L, N, O, P, Q, R, S, T, U int32
	var V, W, b, X, Y, l, Z, t, aa, u, ab, ac, ad, ae, af, f int32
	var v, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var n float64
	_, _, _, _, _, _ = G, Q, S, ah, an, ap
	o = 0
	z = m.G0
	g = z - 16
	m.G0 = g
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(A)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if j&36 != 0 {
		goto f
	}
	if j&8 != 0 {
		goto g
	}
	if j&18 == 0 {
		c = o
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if B == 0 {
		c = o
		goto b
	}
	C = m.G0
	p = 16
	h = C - p
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	G = Fn20109(m, D, h+8, E, F)
	a = m.M
	x = *(*int64)(unsafe.Add(a, uint32(h)+8))
	m.G0 = h + p
	c = x
b:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	q = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if q == 0 {
		goto c
	}
	d = q
h:
	y = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if c != y {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+24))
	switch I {
	case 0, 3:
		goto c
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = i
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32))(m, 23789252, d, l0, l1-1, l2+4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if k != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
l:
	m.G0 = g + 16
	return
f:
	w = *(*int64)(unsafe.Add(a, uint32(e)))
	c = w
	goto b
g:
	n = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(n, float64(-9.223372036854775e+18)) != 0 {
		goto m
	}
	if base.F64_gt(n, float64(9.223372036854775e+18)) != 0 {
		goto n
	}
	c = base.I64_trunc_sat_f64_s(n)
	goto b
m:
	c = int64(-9223372036854775807 - 1)
	goto b
n:
	c = 9223372036854775807
	goto b
c:
	*(*int64)(unsafe.Add(a, uint32(g))) = c
	W = m.G0
	b = W - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	X = Fn19928(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		f = 0
		goto e
	}
	l = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	Fn19933(m, b+8, 8887265, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(t+aa))) = uint8(u)
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ab == u {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	if ac&4 != 0 {
		goto d
	}
	ad = Fn19946(m, b+8)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = ad
e:
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = Fn19988(m, ag, f, -1, v, -1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if f != 0 {
		goto o
	}
p:
	m.G0 = b + 112
	goto l
i:
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r != 0 {
		d = r
		goto h
	}
	goto c
a:
	return
j:
	L = *(*int32)(unsafe.Add(a, _consts[143]))
	if L != 0 {
		goto q
	}
r:
	U = *(*int32)(unsafe.Add(a, _consts[157]))
	m.T0[U].(func(*base.Module, int32))(m, k)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto k
q:
	N = *(*int32)(unsafe.Add(a, _consts[150]))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 25704416
	R = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = R - O
	S = 25704452
	T = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = T - 1
	goto r
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = af
	goto e
o:
	aj = *(*int32)(unsafe.Add(a, _consts[143]))
	if aj != 0 {
		goto s
	}
t:
	ar = *(*int32)(unsafe.Add(a, _consts[157]))
	m.T0[ar].(func(*base.Module, int32))(m, f)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto p
s:
	ak = *(*int32)(unsafe.Add(a, _consts[150]))
	al = m.T0[ak].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 25704416
	ao = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = ao - al
	ap = 25704452
	aq = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = aq - 1
	goto t
}
func Fn21151(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Y, f, x, n, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, y, z int32
	var h, aj, ak, c, al, o, am, A, an, ao, B, p, C, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, q, r, i, aB, b, D, s int32
	var E, F, G, d, t, H, I, J, u, K, g, L, j, N, v, O int32
	var P, w, k, Q, R, S, T, U, V, aC, W, e, aD, l int32
	var aE, X int64
	_, _, _, _ = ad, af, av, ax
	Y = m.G0
	f = Y - 32
	m.G0 = f
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto f
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = y + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h != 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if ak <= y {
		goto i
	}
	aE = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	X = base.I64_extend_i32_s(z) + aE<<37
	c = Fn21160(m, l0, X)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
c:
	m.G0 = f + 32
	return
f:
	Z = *(*int32)(unsafe.Add(a, _consts[143]))
	if Z != 0 {
		goto l
	}
m:
	ah = *(*int32)(unsafe.Add(a, _consts[157]))
	m.T0[ah].(func(*base.Module, int32))(m, n)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto g
l:
	aa = *(*int32)(unsafe.Add(a, _consts[150]))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		ad = 25704416
		ae = *(*int32)(unsafe.Add(a, _consts[148]))
		*(*int32)(unsafe.Add(a, _consts[148])) = ae - ab
		af = 25704452
		ag = *(*int32)(unsafe.Add(a, _consts[152]))
		*(*int32)(unsafe.Add(a, _consts[152])) = ag - 1
		goto m
	}
b:
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	goto c
e:
	i = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = i
	if r <= i {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	b = aB + i
	D = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	s = D & 255
	if 0 <= D {
		goto o
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	F = E & 255
	if 0 <= E {
		goto p
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if 0 <= G {
		goto q
	}
	d = f + 24
	t = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= t {
		goto r
	}
	H = 255
	I = t & H
	J = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	u = J & H
	if 0 <= J {
		goto s
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	g = (K&127 | I<<14) & 2080895
	if 0 <= K {
		goto t
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	j = (u<<14 | L&127) & 2080895
	if 0 <= L {
		goto u
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	v = N | g<<14
	O = base.I32_extend8_s(N)
	if 0 <= O {
		goto v
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	w = P&255 | j<<14
	k = j | g<<7
	if 0 <= P {
		goto w
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	R = Q&255 | v<<14
	if 0 <= Q {
		goto x
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	U = T&255 | w<<14
	V = R & 2080895
	if 0 <= T {
		goto y
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	W = 15
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(U<<8&532709120|(aC|V<<(uint(W)%32))) | base.I64_extend_i32_u(int32(uint32(O)>>3)&W|k<<4)<<32
	e = 9
a:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = aD & 2147483647
	l = e
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = l + i
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = h
	aj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	q = h
	r = aj
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c
	q = c
	r = o
	goto e
j:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o <= 3 {
		goto A
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	B = an<<8 | ao
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	p = B
B:
	if base.B2i32(p <= o)&base.B2i32(4 <= p) != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(f))) = X
	Fn21098(m, C, 9282223, f)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, _consts[143]))
	if ar != 0 {
		goto C
	}
D:
	az = *(*int32)(unsafe.Add(a, _consts[157]))
	m.T0[az].(func(*base.Module, int32))(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	goto k
A:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = am
	goto B
C:
	as = *(*int32)(unsafe.Add(a, _consts[150]))
	at = m.T0[as].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = 25704416
	aw = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = aw - at
	ax = 25704452
	ay = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = ay - 1
	goto D
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = r + 1
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = s
	l = 1
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = s<<7&16256 | F
	l = 2
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = F<<7&16256 | s<<14&2080768 | G
	l = 3
	goto d
r:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(t) & 255
	e = 1
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(I<<7&16256 | u)
	e = 2
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(g | u<<7&16256)
	e = 3
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(j | g<<7)
	e = 4
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(v|j<<7) | base.I64_extend_i32_u(int32(uint32(g)>>18))<<32
	e = 5
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(w|v<<7&266354560) | base.I64_extend_i32_u(int32(uint32(k)>>18))<<32
	e = 6
	goto a
x:
	S = 7
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(R&-266354561|w<<(uint(S)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(k)>>11))<<32
	e = S
	goto a
y:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(U&-266354561|V<<7) | base.I64_extend_i32_u(int32(uint32(k)>>4))<<32
	e = 8
	goto a
}
func Fn21195(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, p, q, F, G, H, b, g, r, h, I, s, J, K, L, i int32
	var N, O, t, u, P, Q, c, R, v, w, j, S, x, T, U, V int32
	var k, W, X, y, z, Y, Z, aa, ab, ac, l, n, ad, A, ae, af int32
	var ag, o, ah, ai, B, C, aj, ak, al, D, am int32
	var d, e, an, ao, f int64
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	q = 8
	F = p<<(uint(q)%32) | int32(uint32(p)>>(uint(q)%32))
	*(*uint16)(unsafe.Add(a, uint32(E)+2)) = uint16(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+58)))
	if G != 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if c == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = v + c
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(w) <= uint32(j) {
		goto h
	}
	if j != 0 {
		goto i
	}
	x = 64
j:
	e = base.I64_extend_i32_s(x)
k:
	if uint64(e) < uint64(base.I64_extend_i32_u(w)) {
		e = e << 1
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = Fn19928(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto d
	}
	k = Fn19932(m, T, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = k
	*(*uint32)(unsafe.Add(a, uint32(l1)+20)) = uint32(e)
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	y = k
	z = X
l:
	if c != 0 {
		goto m
	}
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = Y + c
c:
	an = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn21122(m, l0, an+ao<<37, aa, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if 4 <= uint32(n) {
		goto o
	}
	if n != 0 {
		goto p
	}
	A = 64
q:
	f = base.I64_extend_i32_u(A)
r:
	if uint64(f) < 4 {
		f = f << 1
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = Fn19928(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto e
	}
	o = Fn19932(m, ae, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = o
	*(*uint32)(unsafe.Add(a, uint32(l1)+20)) = uint32(f)
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = o
	C = ai
s:
	*(*int32)(unsafe.Add(a, uint32(B+C))) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aj + 4
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	ak = 257
	*(*uint16)(unsafe.Add(a, uint32(l1)+57)) = uint16(ak)
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = al + D
	am = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = am + D
	return
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = Z + 1
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	goto b
g:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+57)))
	if H == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if g <= 0 {
		goto b
	}
	r = g + 9
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(r) <= uint32(h) {
		goto u
	}
	if h != 0 {
		goto v
	}
	s = 64
w:
	d = base.I64_extend_i32_s(s)
x:
	if uint64(d) < uint64(base.I64_extend_i32_u(r)) {
		d = d << 1
		goto x
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = Fn19928(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto f
	}
	i = Fn19932(m, J, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if i == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(d)
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = O
	u = i
y:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(t+u))) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q + 1
	goto b
u:
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = g
	u = I
	goto y
v:
	s = h
	goto w
a:
	return
h:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = S
	z = v
	goto l
i:
	x = j
	goto j
m:
	base.MemoryCopy(m, y+z, R, c)
	goto n
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	goto t
o:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = ad
	C = l
	goto s
p:
	A = n
	goto q
}
func Fn21439(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, d, b, i, c, j, x, y, k, z, A, l, f, e, B, C int32
	var n, D, E, o, p, F, q, G, H, r, s, I, J, K, t, u int32
	var L, N, O, g, h, P, v, Q, R, S, T, U, V int32
	w = m.G0
	d = w - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if i&5 == 1 {
		goto g
	}
h:
	m.G0 = d + 16
	return
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2067)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2066)))
	if j&x == 0 {
		goto b
	}
	switch j - 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	case 3:
		goto k
	}
b:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2065)))
	if c == 32 {
		goto c
	}
	if f&4 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+113)))
	if B&2 != 0 {
		goto l
	}
	n = 4
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+113)))
	E = D | 2
	*(*uint8)(unsafe.Add(a, uint32(e)+113)) = uint8(E)
	o = n
m:
	if o != 0 {
		goto c
	}
	p = 8526700
n:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 32
	F = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(F)
	q = 9187180
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	H = G & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(H)
	g = p
	h = q
d:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if P&8 == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if v != 0 {
		goto o
	}
p:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if S <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	Fn21519(m, l1, l0, 8567052, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto q
	}
a:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	V = U | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+113)) = uint8(V)
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	u = 9201932
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	O = N & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(O)
	g = t
	h = u
	goto d
r:
	if c == 16 {
		goto a
	}
	if f&1 == 0 {
		goto a
	}
	t = 8526700
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 16
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	s = 9190860
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	K = J & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(K)
	g = r
	h = s
	goto d
c:
	switch c - 8 {
	case 0, 8:
		goto a
	default:
	}
	if f&2 == 0 {
		goto r
	}
	r = 8526700
	goto f
i:
	if (c-8)&-9 == 0 {
		goto b
	}
	t = 8670361
	goto e
j:
	if c == 16 {
		goto b
	}
	r = 8670361
	goto f
k:
	if i&2 != 0 {
		goto s
	}
	k = 4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	A = z | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+113)) = uint8(A)
	l = k
t:
	if c == 32 {
		goto b
	}
	if l != 0 {
		goto b
	}
	p = 8670361
	goto n
s:
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = y
	goto t
l:
	C = *(*int32)(unsafe.Add(a, uint32(e)+28))
	o = C
	goto m
o:
	Q = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if Q <= 0 {
		goto a
	}
	goto p
q:
	return
}
func Fn21454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, p, q, r, s, t, u, e, v, J, K, w, x, y, L, j int32
	var N, f, O, P, Q, R, b, S, z, T, k, U, V, W, A, B int32
	var C, g, D, X, Y, Z, l, E, aa, ab, ac, c, ad, ae, af, h int32
	var ag, d, ah, F, ai, aj, ak, al, am, i, an, G, H, ao, ap, aq int32
	var n int32
	var ar, as, I, at int64
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	if p != 0 {
		e = p
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if q != 0 {
		e = q
		goto b
	}
	if l2 == 1 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if s != 0 {
		e = s
		goto b
	}
	t = 12
i:
	u = *(*int32)(unsafe.Add(a, uint32(t+l1)))
	if u != 0 {
		e = u
		goto b
	}
	return 2
b:
	v = l1 + l2<<2 + 192
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if J != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ar = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if ar == 2 {
		goto j
	}
k:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+454)))
	af = m.G0
	h = af - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	ag = *(*int32)(unsafe.Add(a, _consts[160]))
	d = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, 1, 12)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if d == 0 {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	F = Fn21369(m, h+12, 25520568, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if F != 0 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn21370(m, l0, l1, l2, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	i = 0
e:
	m.G0 = h + 16
	if i != 0 {
		n = i
		goto f
	}
d:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+455)))
	G = 2
	if an == G {
		goto n
	}
	H = 1
o:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+454)))
	ap = Fn22048(m, l0, l1, l2, e, H, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	n = ap
f:
	return n
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if r != 0 {
		e = r
		goto b
	}
	t = 20
	goto i
j:
	if l2 == 1 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if x != 0 {
		j = x
		goto g
	}
	y = 12
q:
	L = *(*int32)(unsafe.Add(a, uint32(y+l1)))
	j = L
g:
	N = m.G0
	f = N - 16
	m.G0 = f
	O = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	as = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if as != 2 {
		c = o
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	if P&65538 != 65536 {
		c = o
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+454)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	R = *(*int32)(unsafe.Add(a, _consts[160]))
	b = m.T0[R].(func(*base.Module, int32, int32) int32)(m, 1, 120)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if b == 0 {
		goto r
	}
	z = b + 4
	Fn21755(m, z, j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(Q)
	I = *(*int64)(unsafe.Add(a, uint32(l0)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	at = base.I64_div_s(I, int64(2))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	k = Fn21369(m, f+12, 25520624, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if k == 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A != 0 {
		goto t
	}
u:
	Fn21754(m, z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[161]))
	m.T0[ab].(func(*base.Module, int32))(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	c = k
c:
	m.G0 = f + 16
	if c != 0 {
		n = c
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	if ad != 0 {
		goto d
	}
	goto k
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if w != 0 {
		j = w
		goto g
	}
	y = 20
	goto q
a:
	return 0
r:
	c = 27
	goto c
s:
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn21370(m, l0, l1, l2, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = 0
	goto c
t:
	if k != 0 {
		goto v
	}
	B = 0
w:
	C = 0
	g = B + 36
	D = A
x:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if X != 0 {
		goto y
	}
	l = D
z:
	E = C + 1
	if uint32(E) < uint32(l) {
		C = E
		g = g + 28
		D = l
		goto x
	}
	goto u
v:
	B = b
	goto w
y:
	Fn21361(m, g, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Z
	goto z
l:
	i = 27
	goto e
m:
	aj = *(*int32)(unsafe.Add(a, _consts[161]))
	m.T0[aj].(func(*base.Module, int32))(m, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	i = F
	goto e
n:
	H = G
	goto o
}
func Fn22271(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, H, i, o, p, j, q, I, J, c, r, K, L, s, N, O int32
	var P, t, u, d, b, k, Q, R, e, S, f, T, v, w, U, x int32
	var V, W, X, y, z, l, Y, A, Z, aa, ab, ac, ad, g, B, h int32
	var C, ae, D, af, ag, ah, ai, aj, ak, E, al, F, G, am, an, ao int32
	var ap int32
	_ = K
	n = 0
	H = m.G0
	i = H - 1024
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = l1
	if l1 != 0 {
		goto d
	}
	o = n
e:
	p = l0 + 232
	j = o
f:
	q = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if I == q {
		goto g
	}
	y = q
h:
	if l1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = i
	z = 1024
	l = j
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = z
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+448)))
	A = 0
	if (base.B2i32(Y == A)|y)&1 == A {
		goto k
	}
l:
	ac = Fn13358(m, p, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	g = ac
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = 0
	if l1 != 0 {
		goto n
	}
	h = l - B + 1024
o:
	if g != 0 {
		goto p
	}
	if h != 0 {
		j = h
		goto f
	}
b:
	m.G0 = i + 1024
	return
d:
	o = l2
	goto e
q:
	Fn22232(m, l0, 8998981)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn22238(m, l0, G)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn22238(m, l0, 8397351)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	c = J
t:
	if c != 0 {
		goto u
	}
	r = 0
	K = Fn22261(m, l0, r, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = Fn22259(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+412)) = s
	O = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if O == 1229209940 {
		c = s
		goto t
	}
	Fn22232(m, l0, 8998981)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+828))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	if uint32(t) < uint32(u) {
		goto v
	}
	d = u
w:
	if uint32(d) < uint32(c) {
		goto x
	}
	b = c
y:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	if k != 0 {
		goto z
	}
A:
	e = Fn22250(m, l0, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if e == 0 {
		goto s
	}
	if b != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+824)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+820)) = e
	f = e
D:
	Fn22254(m, l0, f, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	w = 768
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if U&32 != 0 {
		goto E
	}
	x = base.B2i32(v&2048 == 0)
F:
	if x == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	W = Fn13342(m, V, f, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = W
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = f
	X = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	*(*int32)(unsafe.Add(a, uint32(l0)+412)) = X - b
	y = base.B2i32(d == 0)
	goto h
a:
	return
v:
	d = t
	goto w
x:
	b = d
	goto y
z:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+824))
	if uint32(b) <= uint32(Q) {
		f = k
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+820)) = 0
	Fn22247(m, l0, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto A
B:
	base.MemoryFill(m, e, int32(0), b)
	goto C
E:
	x = base.B2i32(v&w != w)
	goto F
i:
	z = j
	l = 0
	goto j
k:
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	if !(aa < 0) {
		ab = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+448)) = uint8(ab)
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 9237872
	g = -3
	goto m
n:
	h = B + l
	goto o
p:
	if g == 1 {
		goto G
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if ak == 0 {
		goto H
	}
I:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if l1 != 0 {
		goto r
	}
	Fn22242(m, l0, G)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
G:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = C
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	D = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = ae | D
	af = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = af | D
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if ag == C {
		goto J
	}
K:
	Fn22242(m, l0, 8999380)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
L:
	if h == 0 {
		goto b
	}
	if l1 != 0 {
		goto q
	}
	Fn22242(m, l0, 8999003)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
J:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	if ah == 0 {
		goto L
	}
	goto K
H:
	E = g + 7
	if uint32(E) <= 9 {
		goto M
	}
	F = 8866910
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = F
	goto I
M:
	al = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[162])))
	F = al
	goto N
}
func Fn22528(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, b, c, q, O, P, Q, R, r, s, S, t, T, U, V, W int32
	var X, u, i, v, w, x, Y, j, g, y, d, k, z, l, A, Z int32
	var aa, ab, ac, ad, B, n, ae, h, C, D, E, F, G, o, H, af int32
	var ag, ah, ai, aj, ak, e, I, al, am, p, an, ao, ap, aq, ar, as int32
	var J, at, au, av, K, aw, ax, ay, L, az, aA, aB, f int32
	N = m.G0
	b = N - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q == 0 {
		goto e
	}
	r = q
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	t = r - 1
	if t != 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	u = W
	i = X
i:
	v = 1
	w = i + v
	x = u - v
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	j = Y | S<<8
	g = j - 2
	if uint32(g) <= uint32(j) {
		goto j
	}
	y = 0
k:
	if 15 < uint32(j) {
		goto l
	}
	d = y
m:
	if d != 0 {
		goto n
	}
	F = x
	G = w
o:
	o = g - d
	H = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	switch H - 224 {
	case 0:
		goto p
	default:
	case 14:
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = 68
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.T0[ax].(func(*base.Module, int32))(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	L = 1
	if o <= 0 {
		f = L
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+16))
	m.T0[aA].(func(*base.Module, int32, int32))(m, l0, o)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	f = L
d:
	m.G0 = b + 16
	return f
e:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = R
	goto f
a:
	return 0
r:
	f = 0
	goto d
g:
	u = t
	i = s + 1
	goto i
h:
	f = 0
	goto d
j:
	y = g
	goto k
l:
	d = 14
	goto m
n:
	k = x
	z = d
	l = b + 2
	A = w
s:
	if k == 0 {
		goto t
	}
	B = k
	n = A
u:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ae)
	h = 1
	C = n + h
	D = B - h
	E = z - h
	if E != 0 {
		k = D
		z = E
		l = l + h
		A = C
		goto s
	}
	F = D
	G = C
	goto o
t:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		ac = *(*int32)(unsafe.Add(a, uint32(c)))
		ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
		B = ad
		n = ac
		goto u
	}
	f = 0
	goto d
q:
	if uint32(d) < 12 {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ag != 65 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if ah != 100 {
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ai != 111 {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if aj != 98 {
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if ak != 101 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 76
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	p = 8
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = al | am<<(uint(p)%32)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = an | ao<<(uint(p)%32)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ap | aq<<(uint(p)%32)
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[ar].(func(*base.Module, int32, int32))(m, l0, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+296)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = 1
	goto c
p:
	Fn22530(m, l0, b+2, d, o)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
b:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = 78
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	m.T0[au].(func(*base.Module, int32, int32))(m, l0, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn22986(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, B, i, C, c, D, E, F, G, H, I, J, K, j, k int32
	var l, n, o, p, q, L, N, O, e, f, r, P, s, Q, g, t int32
	var R, S, T, u, U, V, W, X, v, Y, Z, aa, ab, w, ac, ad int32
	var ae, af, ag, x, ah, y, ai, z, d, aj, h, ak, al int32
	A = m.G0
	b = A - 48
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < B {
		goto a
	}
	i = l1 + -2440588
	*(*int32)(unsafe.Add(a, uint32(b+44))) = i
	if 1^base.B2i32(i < l1) != 0 {
		goto e
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(l0)+156)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+232))
	m.T0[E].(func(*base.Module, int32, int32, int32))(m, b+32, l0, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < G {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn22977(m, b+16, b+32, c, H, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < J {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+232)) = uint8(K)
	j = c + -1
	*(*int32)(unsafe.Add(a, uint32(b+12))) = j
	if 1^base.B2i32(j < c) == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
a:
	m.G0 = b + 48
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
b:
	return
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if base.B2i32(C <= 5)&base.B2i32(10 < l) != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = n + 1
	*(*int32)(unsafe.Add(a, uint32(b+12))) = o
	if 0^base.B2i32(o < n) == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
f:
	k = c + 2636
	*(*int32)(unsafe.Add(a, uint32(b+8))) = k
	if 0^base.B2i32(k < c) == 0 {
		goto h
	}
	goto g
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = O - 1
	f = 60
	r = b + 4
	if 0 <= e {
		goto k
	}
	s = 1
	Q = base.I32_div_s(e+s, f)
	g = Q - s
l:
	if r != 0 {
		goto m
	}
n:
	t = Fn22976(m, b+32, c, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < S {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if T < t {
		goto o
	}
	v = t
p:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + 1
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+152))
	w = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, l0, 19, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ad < w {
		goto q
	}
r:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+152))
	x = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, l0, 19, 3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y <= x {
		z = y
		goto d
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if int32(uint32(ai)>>4)&1 != 0 {
		z = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = p + 1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = q
	if 0^base.B2i32(q < p) == 0 {
		goto c
	}
	goto j
k:
	P = base.I32_div_s(e, f)
	g = P
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(r))) = e - f*g
	goto n
o:
	u = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if 1^base.B2i32(u < c) != 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = Fn22976(m, b+32, U, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < X {
		goto a
	}
	v = V
	goto p
s:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
q:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if int32(uint32(ae)>>4)&1 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
d:
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+102)) = uint8(d)
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aj
	h = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+122)) = uint16(h)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ak
	*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + d
	*(*uint16)(unsafe.Add(a, uint32(l0)+100)) = uint16(h)
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = N - L + d
	*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Z - v + d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l - d
	goto a
}
func Fn23950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var I, J, e, K, v, l, w, ao, L, N, O, x, P, f, n, b int32
	var ap, g, Q, y, z, h, A, R, aq, ar, c, S, as, T, U, at int32
	var o, B, V, W, C, X, p, Y, D, q, i, j, Z, au, av, aa int32
	var ab, ac, d, ad, aw, ae, af, ax, r, E, s, k, ag, ah, t, ay int32
	var F, G, ai, aj, H, ak, u, al, am, an int32
	_ = ap
	I = 0
	J = l3 + l5
	e = l1 + l5
	if l4 == I {
		P = J
		goto a
	}
	K = l4 + l5
	v = l4 + J
	if base.B2i32(l0 == l5)&base.B2i32(l4 <= l1) == 0 {
		goto e
	}
	f = K
	n = l0 + l4
	b = v
b:
	ap = base.B2i32(uint32(e) < uint32(b))
	if uint32(e) < uint32(b) {
		goto f
	}
	g = e
g:
	Q = 0
	if uint32(e) < uint32(b) {
		goto h
	}
	y = b
i:
	if uint32(f) < uint32(y) {
		goto j
	}
	X = l2
	p = f
	Y = n
	D = Q
k:
	if uint32(p) < uint32(g) {
		goto l
	}
	s = p
	k = D
m:
	if k != 0 {
		goto n
	}
	am = s
	an = l5
o:
	return am - an
a:
	f = l5
	n = l0
	b = P
	goto b
e:
	if l4 <= 0 {
		P = v
		goto a
	}
	l = l0
	w = l5
p:
	if uint32(l) < uint32(l0+l1) {
		goto q
	}
	L = I
r:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(L)
	N = 1
	O = l + N
	x = w + N
	if uint32(x) < uint32(K) {
		l = O
		w = x
		goto p
	}
	f = x
	n = O
	b = v
	goto b
q:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	L = ao
	goto r
f:
	g = b
	goto g
h:
	y = e
	goto i
j:
	z = l2
	h = f
	A = n
	R = Q
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	c = R + aq + l6*ar
	if uint32(c) <= 9 {
		goto t
	}
	if 0 <= c {
		goto u
	}
	T = c + 100
	U = int32(uint32(int32(uint32(T)>>1)*26215) >> 17)
	at = U*246 + T
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(at)
	o = U - 10
c:
	B = 1
	V = z + B
	W = A + B
	C = h + B
	if uint32(C) < uint32(y) {
		z = V
		h = C
		A = W
		R = o
		goto s
	}
	X = V
	p = C
	Y = W
	D = o
	goto k
t:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(c)
	o = 0
	goto c
u:
	S = int32(uint32(int32(uint32(c)>>1)*26215) >> 17)
	as = S*246 + c
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(as)
	o = S
	goto c
l:
	q = X
	i = p
	j = Y
	Z = D
v:
	if uint32(j) < uint32(l0+l1) {
		goto w
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aa = q + 1
	ab = j
	ac = l6 * av
x:
	d = Z + ac
	if uint32(d) <= 9 {
		goto y
	}
	if 0 <= d {
		goto z
	}
	ae = d + 100
	af = int32(uint32(int32(uint32(ae)>>1)*26215) >> 17)
	ax = af*246 + ae
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ax)
	r = af - 10
d:
	E = i + 1
	if uint32(E) < uint32(g) {
		q = aa
		i = E
		j = ab
		Z = r
		goto v
	}
	s = E
	k = r
	goto m
w:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aa = q
	ab = j + 1
	ac = au
	goto x
y:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(d)
	r = 0
	goto d
z:
	ad = int32(uint32(int32(uint32(d)>>1)*26215) >> 17)
	aw = ad*246 + d
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aw)
	r = ad
	goto d
A:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(k)
	return s + 1 - l5
n:
	if 0 < k {
		goto A
	}
	ag = 1
	if uint32(l5) < uint32(g) {
		goto B
	}
	ak = ag
	u = l5
C:
	al = ak + (k ^ -1)
	if al == 0 {
		goto D
	}
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(al)
	am = l5
	an = u + 1
	goto o
B:
	ah = ag
	t = l5
E:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	F = 9
	G = ah - ay + F
	ai = base.B2i32(F < G)
	if F < G {
		goto F
	}
	aj = G
G:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aj)
	H = t + 1
	if uint32(H) < uint32(g) {
		ah = ai
		t = H
		goto E
	}
	ak = ai
	u = H
	goto C
F:
	aj = 0
	goto G
D:
	return l5 - u
}
func Fn24166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aw, b, ax, ay, az, aA, o, i, aB, N, aC, aD, aE, aF, aG, aH int32
	var v, O, aI, P, w, Q, R, aJ, S, aK, aL, T, U, j, aM, aN int32
	var aO, aP, aQ, x, aR, V, y, W, X, aS, Y, aT, aU, Z, aV, aW int32
	var aX, aY, c, f, aZ, p, a0, a1, a2, a3, a4, k, q, aa, a5, a6 int32
	var ab, z, a7, a8, a9, A, ba, ac, B, ad, ae, bb, af, bc, bd, ag int32
	var be, bf, bg, bh, d, g, bi, r, bj, bk, bl, bm, bn, l, s, ah int32
	var bo, bp, ai, C, bq, br, bs, D, bt, aj, E, ak, al, bu, am, bv int32
	var bw, an, bx, by, bz, bA, e, h, bB, t, bC, bD, bE, bF, bG, n int32
	var u, ao, bH, bI, ap, F, bJ, bK, bL, G, aq, bM, H, I, J, bN int32
	var ar, K, as, at, bO, au, bP, bQ, av, L int32
	_, _, _ = a7, bq, bJ
	aw = m.G0
	b = aw - 128
	m.G0 = b
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+40))
	m.T0[ay].(func(*base.Module, int32, int32, int32))(m, b+104, l2, l4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aA {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aB < o {
		goto q
	}
r:
	v = b + 104
	O = 0
	aI = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aI <= O {
		U = O
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if P != 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+0)))
	T = aL
u:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = T
	U = 1
s:
	if U == 0 {
		goto b
	}
	j = 1
v:
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+40))
	m.T0[aN].(func(*base.Module, int32, int32, int32))(m, b+88, l2, l4)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aP {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aQ != 3 {
		goto w
	}
	x = b + 88
	aR = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aR <= 0 {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	if V != 0 {
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+0)))
	Z = aU
z:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = Z
x:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+124, l4)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aX
	c = b + 24
	f = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aZ = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	p = *(*int32)(unsafe.Add(a, uint32(b+120)))
	if p == 0 {
		goto A
	}
	if f < -1 {
		goto c
	}
	if 0&base.B2i32(f == -1) != 0 {
		goto c
	}
	if f == -1 {
		goto B
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(p+f<<1))))
	if a1 != 0 {
		goto c
	}
	k = f
	q = 8
f:
	if k <= 1023 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	aa = q | -32
D:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 1
g:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < a6 {
		z = 5
		goto h
	}
	ab = Fn24731(m, c)
	a = m.M
	if 0 <= ab {
		z = ab
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	z = 5
h:
	a7 = Fn26714(m, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < a9 {
		goto b
	}
	A = b + 88
	ba = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if ba <= 1 {
		goto E
	}
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	if ac != 0 {
		goto F
	}
	bc = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	ag = bd
G:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = ag
E:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(l2)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+16))
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+124, l4)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bg
	d = b + 24
	g = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bi = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bi)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	r = *(*int32)(unsafe.Add(a, uint32(b+120)))
	if r == 0 {
		goto H
	}
	if g < -1 {
		goto d
	}
	if 0&base.B2i32(g == -1) != 0 {
		goto d
	}
	if g == -1 {
		goto I
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(r+g<<1))))
	if bk != 0 {
		goto d
	}
	l = g
	s = 8
i:
	if l <= 1023 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	ah = s | -32
K:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l + 1
j:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bp {
		C = 5
		goto k
	}
	ai = Fn24731(m, d)
	a = m.M
	if 0 <= ai {
		C = ai
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	C = 5
k:
	bq = Fn26714(m, d)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bs {
		goto b
	}
	D = b + 88
	bt = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if bt <= 2 {
		goto L
	}
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	if aj != 0 {
		goto M
	}
	bv = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+8)))
	an = bw
N:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = an
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(l2)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	bz = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+124, l4)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bz
	e = b + 24
	h = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bB = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bB)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
	t = *(*int32)(unsafe.Add(a, uint32(b+120)))
	if t == 0 {
		goto O
	}
	if h < -1 {
		goto e
	}
	if 0&base.B2i32(h == -1) != 0 {
		goto e
	}
	if h == -1 {
		goto P
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(t+h<<1))))
	if bD != 0 {
		goto e
	}
	n = h
	u = 8
l:
	if n <= 1023 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	ao = u | -32
R:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n + 1
m:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bI {
		F = 5
		goto n
	}
	ap = Fn24731(m, e)
	a = m.M
	if 0 <= ap {
		F = ap
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	F = 5
n:
	bJ = Fn26714(m, e)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bL {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(G)+48))
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = aq + 1
	bM = *(*int32)(unsafe.Add(a, uint32(G)))
	H = bM + aq*12
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(H))) = z
	I = b + 104
	J = 0
	if j < J {
		L = J
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if bN <= j {
		L = J
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	if ar != 0 {
		goto S
	}
	bP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+j<<2)))
	av = bQ
T:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = av
	L = 1
o:
	if L != 0 {
		j = j + 1
		goto v
	}
b:
	m.G0 = b + 128
	return
a:
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto b
q:
	if o <= 0 {
		goto p
	}
	N = Fn25472(m, o*12)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if N == 0 {
		goto p
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aD != 0 {
		goto U
	}
V:
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	aH = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aH {
		goto b
	}
	goto r
U:
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn25474(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto V
t:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(P+0))))
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	if R <= w {
		goto W
	}
	S = w
X:
	T = S | 1610612736
	goto u
W:
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	S = aJ + (w - R)
	goto X
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 17
	goto b
y:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(V+0))))
	W = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+32))
	if X <= y {
		goto Y
	}
	Y = y
Z:
	Z = Y | 1610612736
	goto z
Y:
	aS = *(*int32)(unsafe.Add(a, uint32(W)+28))
	Y = aS + (y - X)
	goto Z
A:
	a0 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(a0)
	goto g
B:
	if f != -1 {
		k = f
		q = 8
		goto f
	}
	a3 = Fn26959(m, p)
	a = m.M
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = a3
	q = a4
	goto f
c:
	a2 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(a2)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto g
C:
	aa = q&31 | k<<5
	goto D
F:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(ac+2))))
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	if ae <= B {
		goto aa
	}
	af = B
ab:
	ag = af | 1610612736
	goto G
aa:
	bb = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	af = bb + (B - ae)
	goto ab
H:
	bj = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bj)
	goto j
I:
	if g != -1 {
		l = g
		s = 8
		goto i
	}
	bm = Fn26959(m, r)
	a = m.M
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	l = bm
	s = bn
	goto i
d:
	bl = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bl)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto j
J:
	ah = s&31 | l<<5
	goto K
M:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(aj+4))))
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	if al <= E {
		goto ac
	}
	am = E
ad:
	an = am | 1610612736
	goto N
ac:
	bu = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	am = bu + (E - al)
	goto ad
O:
	bC = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bC)
	goto m
P:
	if h != -1 {
		n = h
		u = 8
		goto l
	}
	bF = Fn26959(m, t)
	a = m.M
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	n = bF
	u = bG
	goto l
e:
	bE = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bE)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto m
Q:
	ao = u&31 | n<<5
	goto R
S:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(ar+j<<1))))
	as = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+32))
	if at <= K {
		goto ae
	}
	au = K
af:
	av = au | 1610612736
	goto T
ae:
	bO = *(*int32)(unsafe.Add(a, uint32(as)+28))
	au = bO + (K - at)
	goto af
}
func Fn25137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, Q, g, d, l, R, S, T, i, f, t, u, U, v, w, V int32
	var x, W, y, z, X, Y, A, Z, aa, B, ab, n, C, ac, ad, D int32
	var ae, E, af, ag, b, F, ah, G, o, ai, H, p, aj, I, J, K int32
	var ak, q, al, L, am, N, e, r, s, c, an, h, ao, ap, aq, ar int32
	var O, as, at, au, P, av, aw, j, ax int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if k == Q {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = k + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(g+k))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	l = base.I32_extend8_s(d)
	if 0 <= l {
		goto f
	}
	i = l0 + 380
	f = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if l&-16 == -32 {
		goto g
	}
	if 29 < uint32((l+62)&255) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if B == f {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(B+g))))
	n = (ab ^ -128) & 255
	if 63 < uint32(n) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	D = 1
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad+d<<(uint(D)%32))+3776)))
	E = 2
	af = *(*int32)(unsafe.Add(a, uint32(ac+ae<<(uint(E)%32)+n<<(uint(E)%32))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d<<6&1984 | n
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = ag + D
	return af
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	return 192
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	T = *(*int32)(unsafe.Add(a, uint32(S+d<<2)))
	return T
b:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if 244 < d {
		e = b
		goto a
	}
	if f == b {
		e = b
		goto a
	}
	if 240 <= d {
		goto h
	}
	if 224 <= d {
		goto i
	}
	if d < 194 {
		e = b
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g+b))))
	N = (am ^ -128) & 255
	if 63 < uint32(N) {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b + 1
	c = d<<6 + N - 12288
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(c) <= 55295 {
		goto k
	}
	if uint32(c) <= 65535 {
		goto l
	}
	if 1114111 < uint32(c) {
		j = 128
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if at <= c {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(P+int32(uint32(c)>>10)&4194302)+uint32(_consts[163]))))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(P+int32(uint32(c)>>4)&126+av<<1))))
	j = c&31 + aw<<2
c:
	ax = *(*int32)(unsafe.Add(a, uint32(ao+j<<2)))
	return ax
g:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.B2i32(f <= t+1)&base.B2i32(0 <= f) != 0 {
		goto b
	}
	u = d & 15
	U = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[164]))))
	v = t + g
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if int32(uint32(U)>>(uint(int32(uint32(w)>>5))%32))&1 == 0 {
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	x = (V ^ -128) & 255
	if 63 < uint32(x) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w<<6&4032 | u<<12 | x
	W = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	y = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = W + y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(z)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y+A>>5<<1))))
	aa = *(*int32)(unsafe.Add(a, uint32(X+Z<<4+A&31<<(uint(y)%32))))
	return aa
d:
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	c = r
	goto j
n:
	r = 65533
	s = e
	goto d
a:
	goto n
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g+b))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>4))+uint32(_consts[165]))))
	G = d & 7
	if int32(uint32(ah)>>(uint(G)%32))&1 == 0 {
		e = b
		goto a
	}
	o = b + 1
	if f == o {
		goto o
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g+o))))
	H = ai ^ 128
	if 63 < uint32(H) {
		e = o
		goto a
	}
	p = b + 2
	if f == p {
		e = f
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(p+g))))
	I = (aj ^ -128) & 255
	if 63 < uint32(I) {
		e = p
		goto a
	}
	r = H<<6 | I | (F<<12&258048 | G<<18)
	s = b + 3
	goto d
o:
	e = f
	goto a
i:
	J = d & 15
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g+b))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[164]))))
	if int32(uint32(ak)>>(uint(int32(uint32(K)>>5))%32))&1 == 0 {
		e = b
		goto a
	}
	q = b + 1
	if q == f {
		e = f
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q+g))))
	L = (al ^ -128) & 255
	if 63 < uint32(L) {
		e = q
		goto a
	}
	r = K<<6&4032 | J<<12 | L
	s = b + 2
	goto d
k:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap+int32(uint32(c)>>4)&268435454))))
	j = c&31 + aq<<2
	goto c
l:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(c) < 56320 {
		goto p
	}
	O = 0
q:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar+O+int32(uint32(c)>>4)&268435454))))
	j = c&31 + as<<2
	goto c
p:
	O = 640
	goto q
m:
	au = *(*int32)(unsafe.Add(a, uint32(h)+36))
	j = au
	goto c
}
func Fn25161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aF, b, w, aG, O, P, x, aH, h, i, aI, Q, aJ, R, j, aK int32
	var y, z, aL, S, aM, A, aN, T, U, V, W, X, B, aO, k, l int32
	var aP, Y, aQ, Z, n, aR, C, D, aS, aa, aT, E, aU, ab, ac, ad int32
	var ae, F, aV, o, af, aW, ag, aX, d, e, aY, p, c, ah, aZ, ai int32
	var a0, aj, a1, q, a2, ak, a3, al, f, am, a4, an, a5, g, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, ao, ap, G, bj, r int32
	var s, bk, aq, bl, ar, t, bm, H, I, bn, as, bo, J, bp, at, au int32
	var av, bq, br, bs, aw, bt, K, bu, bv, bw, bx, by, ax, bz, ay, az int32
	var bA, bB, bC, bD, bE, bF, L, bG, bH, bI, bJ, bK, u, bL, aA, aB int32
	var bM, bN, bO, aC, bP, aD, aE, bQ, bR, v, bS, bT, N int32
	_, _, _, _, _, _, _, _ = bu, bx, bD, bG, bJ, bM, bQ, bS
	aF = m.G0
	b = aF - 96
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch aG + 1 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
e:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	F = base.I32_extend16_s(ae)
	if ae&17 != 0 {
		o = 0
		goto f
	}
	if F&2 != 0 {
		o = l0 + 6
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = aV
f:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if F < 0 {
		goto o
	}
	ag = F >> 5
p:
	aX = Fn25774(m, o+af<<1, ag-af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = (aX - o) >> 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = d + 1
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if p < 0 {
		goto q
	}
	c = p >> 5
r:
	if c <= e {
		goto g
	}
	if uint32(c) <= uint32(d) {
		goto g
	}
	ah = 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p&2 != 0 {
		goto s
	}
	ai = aZ
t:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(d<<(uint(ah)%32)+ai))))
	if a0 == 91 {
		f = ah
		goto b
	}
g:
	if c < d+5 {
		goto c
	}
	if uint32(c) <= uint32(d) {
		goto c
	}
	aj = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p&2 != 0 {
		goto u
	}
	q = a1
v:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(q+d<<1))))
	switch a2 - 91 {
	case 0:
		goto w
	case 1:
		goto x
	default:
		f = aj
	}
b:
	am = f
y:
	if am != 0 {
		goto z
	}
A:
	N = 0
h:
	m.G0 = b + 96
	return N
m:
	W = 0
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	B = base.I32_extend16_s(X)
	if X&17 != 0 {
		k = W
		goto i
	}
	if B&2 != 0 {
		k = l0 + 6
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = aO
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B < 0 {
		goto B
	}
	Y = B >> 5
C:
	aQ = Fn25774(m, k+l<<1, Y-l)
	a = m.M
	Z = aQ - k
	n = Z >> 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if C < 0 {
		goto D
	}
	D = C >> 5
E:
	if D != n {
		goto F
	}
	ac = W
	ad = l
G:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	*(*int32)(unsafe.Add(a, uint32(l3))) = base.B2i32(ac != 0)
	goto e
n:
	O = 0
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	x = base.I32_extend16_s(P)
	if P&17 != 0 {
		h = O
		goto j
	}
	if x&2 != 0 {
		h = l0 + 6
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = aH
j:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x < 0 {
		goto H
	}
	Q = x >> 5
I:
	aJ = Fn25774(m, h+i<<1, Q-i)
	a = m.M
	R = aJ - h
	j = R >> 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if y < 0 {
		goto J
	}
	z = y >> 5
K:
	if z != j {
		goto L
	}
	U = O
	V = i
M:
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	if U != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	N = 0
	goto h
H:
	Q = aI
	goto I
J:
	z = aK
	goto K
L:
	if uint32(j) < uint32(z) {
		goto N
	}
	A = 65535
O:
	aN = base.B2i32(A == 40)
	if A == 40 {
		goto P
	}
	T = i
Q:
	U = aN
	V = T
	goto M
N:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y&2 != 0 {
		goto R
	}
	S = aL
S:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(S+R))))
	A = aM
	goto O
R:
	S = l0 + 6
	goto S
P:
	T = j + 1
	goto Q
B:
	Y = aP
	goto C
D:
	D = aR
	goto E
F:
	if uint32(n) < uint32(D) {
		goto T
	}
	E = 65535
U:
	aU = base.B2i32(E == 40)
	if E == 40 {
		goto V
	}
	ab = l
W:
	ac = aU
	ad = ab
	goto G
T:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C&2 != 0 {
		goto X
	}
	aa = aS
Y:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aa+Z))))
	E = aT
	goto U
X:
	aa = l0 + 6
	goto Y
V:
	ab = n + 1
	goto W
o:
	ag = aW
	goto p
Z:
	bb = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bb)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24309316
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+12))
	m.T0[bf].(func(*base.Module, int32, int32, int32, int32))(m, l0, bc, bd, b+12)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bi != 1 {
		goto k
	}
	ao = 0
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	G = base.I32_extend16_s(ap)
	if ap&17 != 0 {
		r = ao
		goto l
	}
	if G&2 != 0 {
		r = l0 + 6
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = bj
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if G < 0 {
		goto aa
	}
	aq = G >> 5
ab:
	bl = Fn25774(m, r+s<<1, aq-s)
	a = m.M
	ar = bl - r
	t = ar >> 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if H < 0 {
		goto ac
	}
	I = H >> 5
ad:
	if I != t {
		goto ae
	}
	au = ao
	av = s
af:
	*(*int32)(unsafe.Add(a, uint32(l1))) = av
	if au != 0 {
		goto k
	}
	bq = Fn26607(m, g)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn24939(m, bq)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	v = 0
d:
	bS = Fn26714(m, b+12)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	N = v
	goto h
q:
	c = aY
	goto r
s:
	ai = l0 + 6
	goto t
x:
	if uint32(c) <= uint32(e) {
		f = aj
		goto b
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(q+e<<1))))
	f = base.B2i32(al&65503 == 80) | base.B2i32(al == 78)
	goto b
c:
	am = 0
	goto y
w:
	if uint32(c) <= uint32(e) {
		goto c
	}
	ak = 1
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(q+e<<(uint(ak)%32)))))
	if a3 == 58 {
		f = ak
		goto b
	}
	goto c
u:
	q = l0 + 6
	goto v
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 23990908
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	an = Fn25472(m, 152)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if an != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	goto A
a:
	return 0
ag:
	g = Fn26669(m, an, l0, b+80, 0, b+76)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a7 <= 0 {
		goto Z
	}
	a8 = Fn26607(m, g)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn24939(m, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto ah
k:
	if l4 == 0 {
		v = g
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l2 == 0 {
		goto ai
	}
	if aw == 0 {
		goto aj
	}
ak:
	u = 0
	bL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aA = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	if aA < u {
		goto al
	}
	aB = aA >> 5
am:
	bM = Fn26751(m, l4, u, u, b+12, u, aB)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aC = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	bP = 59
	*(*uint16)(unsafe.Add(a, uint32(b)+94)) = uint16(bP)
	if aC < 0 {
		goto an
	}
	aD = aC >> 5
ao:
	aE = 0
	bQ = Fn26711(m, l4, aD, aE, b+94, aE, 1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	v = g
	goto d
aa:
	aq = bk
	goto ab
ac:
	I = bm
	goto ad
ae:
	if uint32(t) < uint32(I) {
		goto ap
	}
	J = 65535
aq:
	bp = base.B2i32(J == 41)
	if J == 41 {
		goto ar
	}
	at = s
as:
	au = bp
	av = at
	goto af
ap:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H&2 != 0 {
		goto at
	}
	as = bn
au:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(as+ar))))
	J = bo
	goto aq
at:
	as = l0 + 6
	goto au
ar:
	at = t + 1
	goto as
ai:
	if aw == 1 {
		goto av
	}
aw:
	ax = 0
	bz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ay = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	if ay < ax {
		goto ax
	}
	az = ay >> 5
ay:
	bA = Fn26753(m, l4, b+12, ax, az)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = 59
	*(*uint16)(unsafe.Add(a, uint32(b)+94)) = uint16(bC)
	bD = Fn26695(m, bA, b+94, 0, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	v = g
	goto d
av:
	bt = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+94)) = uint16(bt)
	K = 0
	bu = Fn26711(m, b+12, K, K, b+94, K, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = 41
	*(*uint16)(unsafe.Add(a, uint32(b)+94)) = uint16(bw)
	bx = Fn26695(m, b+12, b+94, 0, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto aw
ax:
	az = bz
	goto ay
aj:
	bF = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+94)) = uint16(bF)
	L = 0
	bG = Fn26711(m, b+12, L, L, b+94, L, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = 41
	*(*uint16)(unsafe.Add(a, uint32(b)+94)) = uint16(bI)
	bJ = Fn26695(m, b+12, b+94, 0, 1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto ak
al:
	aB = bL
	goto am
an:
	aD = bO
	goto ao
}
func Fn25306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, b, k, W, x, p, X, Y, d, Z, aa, y, ab, ac, ad, g int32
	var ae, z, af, q, A, B, C, r, s, D, ag, t, E, F, G, H int32
	var ah, ai, h, u, aj, ak, c, al, l, i, am, I, an, ao, ap, j int32
	var aq, J, ar, as, at, au, e, av, aw, K, v, ax, ay, az, L, aA int32
	var aB, N, aC, O, P, aD, aE, Q, R, n, aF, aG, aH, aI, S, aJ int32
	var T, aK, o, f, aL, w, aM, aN int32
	var U int64
	_ = aM
	V = m.G0
	b = V - 112
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if k < W {
		goto h
	}
i:
	m.G0 = b + 112
	return
h:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k <= x {
		goto j
	}
	p = k - 1
k:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+40))
	d = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, l1, p)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if uint32(d) <= 55295 {
		goto l
	}
	if uint32(d) <= 65535 {
		goto m
	}
	if 1114111 < uint32(d) {
		g = 3596
		goto b
	}
	if 919551 < uint32(d) {
		g = 13540
		goto b
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[166]))))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+ac<<1)+uint32(_consts[167]))))
	g = d&31 + ad<<2
b:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[167]))))
	z = ae & 7
	if 0 < z {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = 1
	if z == 0 {
		r = q
		s = A
		goto e
	}
	if uint32(d) < 65536 {
		goto o
	}
	B = -2
p:
	C = B + p
	if q <= C {
		p = C
		goto k
	}
	r = q
	s = A
e:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	t = D
	E = r
	F = base.B2i32(D < ag)
	G = s
q:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = U
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l1
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 24309316
	if F == H {
		w = t
		goto f
	}
	h = t
	u = G
r:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+40))
	c = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, l1, h)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if uint32(c) < 65536 {
		goto s
	}
	l = 2
t:
	i = l + h
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	if uint32(c) <= 55295 {
		goto u
	}
	if uint32(c) <= 65535 {
		goto v
	}
	if 1114111 < uint32(c) {
		j = 3596
		goto c
	}
	if 919551 < uint32(c) {
		j = 13540
		goto c
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[166]))))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+ao<<1)+uint32(_consts[167]))))
	j = c&31 + ap<<2
c:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[167]))))
	J = aq & 7
	if J < 0 {
		o = u
		f = i
		goto d
	}
	if u != 0 {
		goto w
	}
	at = Fn26101(m, c, 17334, b+84, b+16, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	e = at
x:
	if l3 == 0 {
		goto g
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+109)))
	if av == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	w = aw
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = w
	aM = Fn26714(m, b+20)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto i
j:
	t = k
	E = x
	F = 1
	G = 1
	goto q
a:
	return
l:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[167]))))
	g = d&31 + aa<<2
	goto b
m:
	if uint32(d) < 56320 {
		goto y
	}
	y = 0
z:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+y)+uint32(_consts[167]))))
	g = d&31 + ab<<2
	goto b
y:
	y = 640
	goto z
n:
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = af
	s = 0
	goto e
o:
	B = -1
	goto p
A:
	w = f
	goto f
s:
	l = 1
	goto t
d:
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if f < aL {
		h = f
		u = o
		goto r
	}
	goto A
u:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[167]))))
	j = c&31 + am<<2
	goto c
v:
	if uint32(c) < 56320 {
		goto B
	}
	I = 0
C:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+I)+uint32(_consts[167]))))
	j = c&31 + an<<2
	goto c
B:
	I = 640
	goto C
w:
	ar = Fn26105(m, c, 17334, b+84, b+16, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	e = ar
	goto x
g:
	K = 0
	v = base.B2i32(J == K)
	if e < K {
		o = v
		f = i
		goto d
	}
	if uint32(e) <= 31 {
		goto D
	}
	L = b + 20
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if aA&1 != 0 {
		goto E
	}
F:
	N = 0
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = int32(*(*int16)(unsafe.Add(a, uint32(b)+24)))
	if O < N {
		goto G
	}
	P = O >> 5
H:
	Fn26750(m, b+20, N, P, e)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(b)+24)))
	if Q < 0 {
		goto I
	}
	R = Q >> 5
J:
	n = R
K:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	m.T0[aH].(func(*base.Module, int32, int32, int32, int32))(m, l1, aF, i, b+20)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if n == l {
		o = v
		f = i
		goto d
	}
	S = n - l
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	T = S + aJ
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = T
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aK + S
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	o = v
	f = h + n
	goto d
D:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	Fn26706(m, b+20, 0, b+12, e)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	n = e
	goto K
E:
	aB = 2
	*(*uint16)(unsafe.Add(a, uint32(L)+4)) = uint16(aB)
	goto F
G:
	P = aC
	goto H
I:
	R = aE
	goto J
}
func Fn25842(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, T, b, H, U, v, V, q, r, W, X, I, s, i, Y, Z int32
	var aa, e, J, K, L, ab, w, t, ac, N, j, O, c, x, u, ad int32
	var y, ae, af, ag, ah, k, z, P, ai, aj, ak, al, am, l, d, an int32
	var A, ao, ap, aq, ar, n, B, Q, as, at, au, av, aw, ax, ay, az int32
	var o, aA, aB, C, D, aC, f, R, aD, aE, S, aF, aG, g, aH, aI int32
	var p, aJ, aK, E, h, aL, aM, aN, aO, aP, aQ, F int32
	_, _, _, _ = ai, ak, as, au
	G = 0
	T = m.G0
	b = T - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = G
	H = Fn26851(m, 8581710, 9357320, b+204)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	v = Fn26853(m, H, 8550685, H, b+204)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = q
	if 212 < uint32(l1) {
		s = q
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[168])))
	if r == 0 {
		s = q
		goto c
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[169]))))
	if W <= 0 {
		s = q
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[170]))))
	if X != 0 {
		goto m
	}
	I = 0
n:
	s = I
c:
	i = Fn26852(m, v, s, b+200, b+204)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if 0 < Z {
		goto o
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	J = 40
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J
	*(*uint16)(unsafe.Add(a, uint32(b)+152)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 153
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 97
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(e)
	K = 46
	L = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ab = m.G0
	w = ab - 16
	m.G0 = w
	*(*uint16)(unsafe.Add(a, uint32(w)+14)) = uint16(K)
	if L <= e {
		j = e
		goto d
	}
	t = L << 1
p:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(t+(i-2)))))
	if K != ac {
		goto q
	}
	j = i + t - 2
d:
	m.G0 = w + 16
	O = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if j == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 2
	c = b + 24
	x = (j - i) >> 1
	u = O + (x ^ -1)
	ad = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	y = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if y == 0 {
		goto s
	}
	if u < -1 {
		goto e
	}
	if 1&base.B2i32(u == -1) != 0 {
		goto e
	}
	if u != -1 {
		k = u
		z = 8
		goto t
	}
	ag = Fn26959(m, y)
	a = m.M
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = ag
	z = ah
t:
	if k <= 1023 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	P = z | -32
v:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 0
f:
	ai = Fn25470(m, b+88, c, b+204)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn26714(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = x
	l = x
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	d = b + 24
	an = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	A = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if A == 0 {
		goto x
	}
	if l < -1 {
		goto g
	}
	if 1&base.B2i32(l == -1) != 0 {
		goto g
	}
	if l != -1 {
		n = l
		B = 8
		goto y
	}
	aq = Fn26959(m, A)
	a = m.M
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	n = aq
	B = ar
y:
	if n <= 1023 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	Q = B | -32
A:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n + 0
h:
	as = Fn25470(m, b+144, d, b+204)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn26714(m, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn26834(m, v)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	az = *(*int32)(unsafe.Add(a, uint32(b)+144))
	o = Fn26413(m, ay, az, b+204)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if aB <= 0 {
		goto B
	}
	E = 0
	if i == E {
		h = E
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	h = E
b:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if aL != 0 {
		goto C
	}
i:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if aO == 0 {
		F = h
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn25474(m, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	F = h
j:
	m.G0 = b + 208
	return F
a:
	return 0
m:
	I = r + 24013761
	goto n
o:
	Fn26834(m, v)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	F = G
	goto j
q:
	N = t - 2
	if N != 0 {
		t = N
		goto p
	}
	j = e
	goto d
r:
	l = O
	goto w
s:
	ae = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ae)
	goto f
e:
	af = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(af)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto f
u:
	P = z&31 | k<<5
	goto v
x:
	ao = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ao)
	goto h
g:
	ap = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ap)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto h
z:
	Q = B&31 | n<<5
	goto A
B:
	C = 0
	if o == C {
		f = C
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if D == 0 {
		f = C
		goto k
	}
	aC = Fn26403(m, D)
	a = m.M
	f = aC + D
k:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = *(*int32)(unsafe.Add(a, _consts[171]))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	S = aD & aE
	aF = *(*int32)(unsafe.Add(a, _consts[172]))
	if S == aF {
		goto D
	}
	aI = *(*int32)(unsafe.Add(a, _consts[173]))
	if S != aI {
		goto l
	}
	p = Fn25472(m, 12)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if p != 0 {
		*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
		*(*int32)(unsafe.Add(a, uint32(p)+4)) = f + R
		*(*int32)(unsafe.Add(a, uint32(p))) = 24040420
		h = p
		goto b
	}
l:
	Fn26423(m, o)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	h = 0
	goto b
D:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	g = Fn25472(m, 16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if g == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + R
	*(*int32)(unsafe.Add(a, uint32(g))) = 24040444
	h = g
	goto b
C:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn25474(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn25922(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, aF, b, e, i, x, X, Y, y, aG, aH, aI, aJ, aK, aL, c int32
	var Z, aM, aa, z, aN, aO, aP, aQ, aR, d, ab, A, r, ac, f, ad int32
	var s, aS, aT, B, aU, aV, ae, aW, aX, af, aY, aZ, ag, C, ah, ai int32
	var D, E, aj, a0, a1, ak, al, F, t, am, g, an, u, a2, a3, G int32
	var a4, a5, ao, a6, a7, ap, a8, a9, aq, H, ar, as, I, J, at, ba int32
	var bb, au, av, bc, bd, v, be, bf, K, L, j, k, h, aw, N, bg int32
	var O, ax, ay, w, P, bh, bi, az, l, n, Q, o, p, q, R, S int32
	var bj, bk, aA, aB, T, U, V, bl, bm, aC, aD, aE, bn, bo, bp, bq int32
	var br, bs, bt, bu int32
	W = 0
	aF = m.G0
	b = aF - 160
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(W)
	x = 16
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	X = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	Y = i << 2
	if 17 <= i {
		goto g
	}
	c = X
	Z = x
h:
	if e <= Z {
		goto i
	}
	if e <= 0 {
		goto b
	}
	aa = e << 2
	z = Fn25472(m, aa)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aO != 0 {
		goto j
	}
k:
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	d = z
	ab = aa
l:
	A = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r <= A {
		goto d
	}
	ac = r & 3
	if 4 <= uint32(r) {
		goto m
	}
	ah = c
	ai = A
n:
	D = ah
	E = ai << 2
	aj = ac
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = a1
	ak = 4
	al = aj - 1
	if al != 0 {
		D = D + ak
		E = E + ak
		aj = al
		goto o
	}
d:
	F = 0
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if t <= F {
		goto e
	}
	am = t & 3
	if 4 <= uint32(t) {
		goto p
	}
	ar = d
	as = F
q:
	I = ar
	J = as << 2
	at = am
r:
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bb
	au = 4
	av = at - 1
	if av != 0 {
		I = I + au
		J = J + au
		at = av
		goto r
	}
e:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn27070(m, l1, i+e, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	v = 0
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if v < bf {
		goto b
	}
	K = c + Y
	L = d + ab
	if e <= 0 {
		o = v
		p = d
		q = c
		goto c
	}
	if i <= 0 {
		o = v
		p = d
		q = c
		goto c
	}
	j = v
	k = d
	h = c
s:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if aw == N {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = 16
	ay = -16711936
	w = 8
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(int32(uint32((O^base.I32_rotr(O, ax))&ay)>>(uint(w)%32))^base.I32_rotr(O, w)) < uint32(int32(uint32((P^base.I32_rotr(P, ax))&ay)>>(uint(w)%32))^base.I32_rotr(P, w)) {
		goto u
	}
	Fn27074(m, l1, N, j)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	az = h
v:
	l = k + 4
	n = az
w:
	Q = j + 1
	if uint32(L) <= uint32(l) {
		o = Q
		p = l
		q = n
		goto c
	}
	if uint32(n) < uint32(K) {
		j = Q
		k = l
		h = n
		goto s
	}
	o = Q
	p = l
	q = n
c:
	if uint32(q) < uint32(K) {
		goto x
	}
	T = o
y:
	if uint32(p) < uint32(L) {
		goto z
	}
	aE = T
A:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn27070(m, l1, aE, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
b:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bp != 0 {
		goto B
	}
C:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if bs != 0 {
		goto D
	}
f:
	m.G0 = b + 160
	return
g:
	y = Fn25472(m, Y)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if aH != 0 {
		goto E
	}
F:
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = y
	Z = aL
	goto h
a:
	return
E:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn25474(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto F
i:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = aM
	ab = e << 2
	goto l
j:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25474(m, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto k
m:
	f = 0
	ad = A
G:
	s = c + f
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+f)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aT
	B = 4
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+f+B)))
	*(*int32)(unsafe.Add(a, uint32(s+B))) = aV
	ae = 8
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+f+ae)))
	*(*int32)(unsafe.Add(a, uint32(s+ae))) = aX
	af = 12
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+f+af)))
	*(*int32)(unsafe.Add(a, uint32(s+af))) = aZ
	ag = f + 16
	C = ad + B
	if r&2147483644 != C {
		f = ag
		ad = C
		goto G
	}
	if ac == 0 {
		goto d
	}
	ah = c + ag
	ai = C
	goto n
p:
	g = 0
	an = F
H:
	u = d + g
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+g)))
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	G = 4
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+g+G)))
	*(*int32)(unsafe.Add(a, uint32(u+G))) = a5
	ao = 8
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+g+ao)))
	*(*int32)(unsafe.Add(a, uint32(u+ao))) = a7
	ap = 12
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+g+ap)))
	*(*int32)(unsafe.Add(a, uint32(u+ap))) = a9
	aq = g + 16
	H = an + G
	if t&2147483644 != H {
		g = aq
		an = H
		goto H
	}
	if am == 0 {
		goto e
	}
	ar = d + aq
	as = H
	goto q
t:
	Fn27074(m, l1, N, j)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	az = h + 4
	goto v
u:
	Fn27074(m, l1, aw, j)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	l = k
	n = h + 4
	goto w
x:
	R = o
	S = q
I:
	bj = *(*int32)(unsafe.Add(a, uint32(S)))
	Fn27074(m, l1, bj, R)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aA = R + 1
	aB = S + 4
	if uint32(aB) < uint32(K) {
		R = aA
		S = aB
		goto I
	}
	T = aA
	goto y
z:
	U = T
	V = p
J:
	bl = *(*int32)(unsafe.Add(a, uint32(V)))
	Fn27074(m, l1, bl, U)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aC = U + 1
	aD = V + 4
	if uint32(aD) < uint32(L) {
		U = aC
		V = aD
		goto J
	}
	aE = aC
	goto A
B:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25474(m, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto C
D:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn25474(m, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn26107(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, z, j, A, B, C, d, e, k, c, l, b, n, o, g, p int32
	var q, r, s, D, t, E, F, h, u, v, w, G, x, H, I, f int32
	var y int32
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	if uint32(l0) <= 55295 {
		goto e
	}
	if uint32(l0) <= 65535 {
		goto f
	}
	if 1114111 < uint32(l0) {
		d = 3596
		goto a
	}
	if 919551 < uint32(l0) {
		d = 13540
		goto a
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[166]))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+B<<1)+uint32(_consts[167]))))
	d = l0&31 + C<<2
a:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[167]))))
	if e&8 == 0 {
		goto g
	}
	k = int32(uint32(e)>>3) & 8190
	c = k + 24077218
	l = int32(*(*int16)(unsafe.Add(a, uint32(k)+uint32(_consts[174]))))
	b = l & 65535
	if l < 0 {
		goto h
	}
	if b&128 == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b&127)+uint32(_consts[175]))))
	o = 2
	if b&256 != 0 {
		goto i
	}
	g = c + n<<1
j:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	q = int32(uint32(p)>>4) & 15
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + p&15<<1 + 2
	return q
k:
	return l0 ^ -1
c:
	if f == l0 {
		goto l
	}
	y = i
m:
	return y ^ f
e:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[167]))))
	d = l0&31 + z<<2
	goto a
f:
	if uint32(l0) < 56320 {
		goto n
	}
	j = 0
o:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+j)+uint32(_consts[167]))))
	d = l0&31 + A<<2
	goto a
n:
	j = 640
	goto o
g:
	if e&2 == 0 {
		f = l0
		goto c
	}
	f = l0 + base.I32_extend16_s(e)>>7
	goto c
b:
	if b&512 != 0 {
		goto p
	}
	if e&2 == 0 {
		goto d
	}
	if b&16 == 0 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b&15)+uint32(_consts[175]))))
	s = 0
	if b&256 == s {
		goto q
	}
	t = c + r<<2
	E = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(t)+2)))
	h = E<<16 | F
r:
	if b&1024 != 0 {
		goto s
	}
	u = h
t:
	return u + l0
h:
	if l2&7 == 0 {
		goto u
	}
	if l0 == 73 {
		goto v
	}
	if l0 != 304 {
		goto b
	}
	return 105
u:
	if l0 == 73 {
		goto w
	}
	if l0 != 304 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 24075568
	return 2
w:
	return 105
v:
	return 305
i:
	g = c + n<<(uint(o)%32) + o
	goto j
p:
	return l0 ^ -1
d:
	if b&2 != 0 {
		goto x
	}
	if b&1 == 0 {
		goto k
	}
	v = 0
y:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(v)%32))^int64(int32(-1)))&b)+uint32(_consts[175]))))
	if b&256 == 0 {
		goto z
	}
	x = c + w<<2
	H = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(x)+2)))
	f = H<<16 | I
	goto c
q:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c+r<<1))))
	h = D
	goto r
s:
	u = s - h
	goto t
x:
	v = 1
	goto y
z:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c+w<<1))))
	f = G
	goto c
l:
	y = -1
	goto m
}
func Fn26238(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, e, d, f int32
	var aa, g, ab, ac int32
	var ad, ae, af int64
	h = m.G0
	b = h - 256
	m.G0 = b
	c = Fn25472(m, 84)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	if c != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
b:
	m.G0 = b + 256
	return
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	j = *(*int32)(unsafe.Add(a, _consts[176]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	ad = *(*int64)(unsafe.Add(a, _consts[177]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, _consts[178]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	af = *(*int64)(unsafe.Add(a, _consts[179]))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	k = Fn26226(m, 9201354, b+32, b, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	n = Fn26226(m, 9190465, b+32, b, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	p = Fn26226(m, 9185531, b+32, b, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	r = Fn26226(m, 9202188, b+32, b, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	t = Fn26226(m, 9191066, b+32, b, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	v = Fn26226(m, 9187245, b+32, b, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	x = Fn26226(m, 9178913, b+32, b, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = x
	z = Fn26226(m, 9176337, b+32, b, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z
	B = Fn26226(m, 9167938, b+32, b, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B
	D = Fn26226(m, 9166217, b+32, b, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = D
	F = Fn26226(m, 8496074, b+32, b, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = F
	H = Fn26226(m, 9176656, b+32, b, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = H
	J = Fn26226(m, 9176638, b+32, b, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = J
	L = Fn26226(m, 9176692, b+32, b, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = L
	O = Fn26226(m, 9176674, b+32, b, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = O
	Q = Fn26226(m, 9176710, b+32, b, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Q
	S = Fn26226(m, 9210963, b+32, b, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = S
	U = Fn26226(m, 9163284, b+32, b, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = U
	W = Fn26226(m, 9163301, b+32, b, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = W
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Y <= 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto b
	}
	d = 0
g:
	f = *(*int32)(unsafe.Add(a, uint32(e+d)))
	if f != 0 {
		goto h
	}
c:
	g = d + 4
	if g != 80 {
		d = g
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn25474(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
	goto b
e:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Z == 0 {
		goto i
	}
	goto f
h:
	Fn26224(m, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn26252(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, s, t, u, v, h, j, H, I, aa, w, x, ab, J, y, K int32
	var o, p, k, L, z, ac, N, ad, A, O, b, d, e, i, P, l int32
	var Q, R, ae, B, C, af, S, D, T, q, r, n, U, E, ag, V int32
	var ah, F, W, c, f, g, X, Y, Z int32
	G = 0
	s = l0
	t = l1
	u = G
	v = G
m:
	h = s + 1
	j = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if j == 0 {
		goto n
	}
	if j < 0 {
		goto c
	}
	H = 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[180]))))
	switch I {
	case 0:
		goto c
	case 1:
		goto o
	case 2:
		b = j
		d = h
		e = H
		goto a
	default:
	}
	b = I
	d = h
	e = 0
a:
	i = t + 1
	P = 0
	l = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if l == P {
		goto p
	}
	if l < 0 {
		goto d
	}
	Q = 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[180]))))
	switch R {
	case 0:
		goto d
	case 1:
		goto q
	case 2:
		c = l
		f = i
		g = Q
		goto b
	default:
	}
	c = R
	f = i
	g = 0
b:
	if (c|b)&255 != 0 {
		goto r
	}
	Z = P
s:
	return Z
n:
	b = 0
	d = h
	e = u
	goto a
e:
	b = p
	d = k
	e = o
	goto a
t:
	b = p
	d = k
	e = 1
	goto a
f:
	K = s + 2
	o = 0
	if y&255 == o {
		goto u
	}
	p = y
	k = K
v:
	if base.I32_extend8_s(p) < 0 {
		goto g
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p&255)+uint32(_consts[180]))))
	switch L {
	case 0:
		goto g
	case 1:
		goto w
	case 2:
		goto t
	default:
		b = L
		d = k
		e = o
		goto a
	}
o:
	if u&255 != 0 {
		b = j
		d = h
		e = H
		goto a
	}
	w = 0
	x = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if x < w {
		b = j
		d = h
		e = w
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[180]))))
	J = 1
	if uint32(J) < uint32((ab-J)&255) {
		b = j
		d = h
		e = w
		goto a
	}
	y = x
	goto f
c:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	y = aa
	goto f
u:
	b = 0
	d = K
	e = o
	goto a
x:
	b = 0
	d = O
	e = o
	goto a
h:
	O = k + 1
	if A&255 != 0 {
		p = A
		k = O
		goto v
	}
	goto x
g:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	A = ad
	goto h
w:
	z = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if z < 0 {
		goto e
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[180]))))
	N = 1
	if uint32(N) < uint32((ac-N)&255) {
		goto e
	}
	A = z
	goto h
p:
	c = 0
	f = i
	g = v
	goto b
i:
	c = r
	f = n
	g = q
	goto b
y:
	c = r
	f = n
	g = 1
	goto b
j:
	T = t + 2
	q = 0
	if D&255 == q {
		goto z
	}
	r = D
	n = T
A:
	if base.I32_extend8_s(r) < 0 {
		goto k
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(r&255)+uint32(_consts[180]))))
	switch U {
	case 0:
		goto k
	case 1:
		goto B
	case 2:
		goto y
	default:
		c = U
		f = n
		g = q
		goto b
	}
q:
	if v&255 != 0 {
		c = l
		f = i
		g = Q
		goto b
	}
	B = 0
	C = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if C < B {
		c = l
		f = i
		g = B
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[180]))))
	S = 1
	if uint32(S) < uint32((af-S)&255) {
		c = l
		f = i
		g = B
		goto b
	}
	D = C
	goto j
d:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	D = ae
	goto j
z:
	c = 0
	f = T
	g = q
	goto b
C:
	c = 0
	f = W
	g = q
	goto b
l:
	W = n + 1
	if F&255 != 0 {
		r = F
		n = W
		goto A
	}
	goto C
k:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	F = ah
	goto l
B:
	E = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if E < 0 {
		goto i
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[180]))))
	V = 1
	if uint32(V) < uint32((ag-V)&255) {
		goto i
	}
	F = E
	goto l
r:
	X = 255
	Y = b&X - c&X
	if Y == 0 {
		s = d
		t = f
		u = e
		v = g
		goto m
	}
	Z = Y
	goto s
}
func Fn26785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, aE, b, aF, j, aG, aH, aI, x, L, aJ, N, aK, aL, aM, k int32
	var l, O, g, P, c, Q, R, y, S, T, U, V, aN, W, aO, aP int32
	var z, X, Y, Z, aQ, aa, aR, aS, n, ab, d, A, e, aT, aU, aV int32
	var aW, aX, p, aY, ac, aZ, ad, ae, B, af, ag, a0, C, ah, ai, a1 int32
	var aj, a2, ak, a3, q, a4, al, D, a5, a6, a7, r, am, E, an, ao int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, ap, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, F, s, aq, ar, bq, as, br, at, G, bs, H, au, bt int32
	var av, bu, t, u, aw, I, ax, ay, J, az, bv, v, f, bw, h, bx int32
	var K, by, w, bz, aA, aB, bA, aC, bB, bC, bD, bE, bF, bG, aD, bH int32
	var bI, o int32
	_, _, _, _, _, _ = bf, bn, bB, bD, bF, bH
	i = 0
	aE = m.G0
	b = aE - 288
	m.G0 = b
	if l3 == i {
		o = i
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aF {
		o = i
		goto c
	}
	if 0 <= l2 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	o = i
c:
	m.G0 = b + 288
	return o
m:
	j = Fn25529(m, l3)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aH {
		o = i
		goto c
	}
	aI = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 24309316
	x = b + 220
	L = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = L
	if uint32(l0) <= 55295 {
		goto t
	}
	if uint32(l0) <= 65535 {
		goto u
	}
	if 1114111 < uint32(l0) {
		k = 3596
		goto d
	}
	if 919551 < uint32(l0) {
		k = 13540
		goto d
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[166]))))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+aL<<1)+uint32(_consts[167]))))
	k = l0&31 + aM<<2
d:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[167]))))
	if l&8 == 0 {
		goto v
	}
	O = int32(uint32(l)>>3) & 8190
	g = O + 24077218
	P = int32(*(*int16)(unsafe.Add(a, uint32(O)+uint32(_consts[174]))))
	c = P & 65535
	if P < 0 {
		goto w
	}
	if c&128 == 0 {
		goto f
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c&127)+uint32(_consts[175]))))
	R = 2
	if c&256 != 0 {
		goto x
	}
	y = g + Q<<1
y:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	T = int32(uint32(S)>>4) & 15
	if T == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = y + S&15<<1 + 2
	d = T
b:
	if d < 0 {
		goto z
	}
	if 32 <= uint32(d) {
		goto A
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = a9
	Fn26706(m, b+224, 0, b+216, d)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bb
n:
	bc = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+156)) = uint16(bc)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 24309316
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	bf = m.T0[be].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, b+224, b+152, l3)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ap = Fn26707(m, b+88, b+152)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn26768(m, ap)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(bk)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24309316
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bn = m.T0[bm].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, bi, b+24, l3)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bp <= 0 {
		goto B
	}
C:
	u = 0
	if l3 == u {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aw {
		goto g
	}
	if u < l2 {
		goto D
	}
	if l2 == u {
		goto E
	}
	ax = 15
F:
	ay = ax
G:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ay
g:
	aC = u
H:
	bB = Fn26714(m, b+24)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = Fn26714(m, ap)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = Fn26714(m, b+152)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aD = aC
I:
	bH = Fn26714(m, b+224)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	o = aD
	goto c
r:
	if l1 != 0 {
		goto m
	}
	if l2 == 0 {
		goto m
	}
	goto s
a:
	return 0
J:
	d = l0 ^ -1
	goto b
e:
	if n == l0 {
		goto K
	}
	ab = L
L:
	d = ab ^ n
	goto b
t:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[167]))))
	k = l0&31 + aJ<<2
	goto d
u:
	if uint32(l0) < 56320 {
		goto M
	}
	N = 0
N:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+N)+uint32(_consts[167]))))
	k = l0&31 + aK<<2
	goto d
M:
	N = 640
	goto N
v:
	if l&2 == 0 {
		n = l0
		goto e
	}
	n = l0 + base.I32_extend16_s(l)>>7
	goto e
f:
	if c&512 != 0 {
		goto O
	}
	if l&2 == 0 {
		goto o
	}
	if c&16 == 0 {
		goto o
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c&15)+uint32(_consts[175]))))
	V = 0
	if c&256 == V {
		goto P
	}
	W = g + U<<2
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(W)+2)))
	z = aO<<16 | aP
Q:
	if c&1024 != 0 {
		goto R
	}
	X = z
S:
	d = X + l0
	goto b
w:
	if l0 == 73 {
		goto T
	}
	if l0 != 304 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 24075568
	d = 2
	goto b
T:
	d = 105
	goto b
x:
	y = g + Q<<(uint(R)%32) + R
	goto y
O:
	d = l0 ^ -1
	goto b
o:
	if c&2 != 0 {
		goto U
	}
	if c&1 == 0 {
		goto J
	}
	Y = 0
V:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(Y)%32))^int64(int32(-1)))&c)+uint32(_consts[175]))))
	if c&256 == 0 {
		goto W
	}
	aa = g + Z<<2
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+2)))
	n = aR<<16 | aS
	goto e
P:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(g+U<<1))))
	z = aN
	goto Q
R:
	X = V - z
	goto S
U:
	Y = 1
	goto V
W:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(g+Z<<1))))
	n = aQ
	goto e
K:
	ab = -1
	goto L
z:
	A = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if l0&-1024 != 55296 {
		goto X
	}
	al = 1
Y:
	D = al & 65535
	if 65025 < uint32(D) {
		goto h
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(A)+14)))
	if uint32(D) < uint32(a5) {
		goto h
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(A)+26)))
	if uint32(a6) <= uint32(D) {
		goto h
	}
	Fn26786(m, b+224, l0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto n
h:
	r = 0
	if l3 == r {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < am {
		goto i
	}
	if r < l2 {
		goto Z
	}
	if l2 == r {
		goto aa
	}
	an = 15
ab:
	ao = an
ac:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ao
i:
	aD = r
	goto I
X:
	e = *(*int32)(unsafe.Add(a, uint32(A)+32))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(l0) <= 65535 {
		goto ad
	}
	if uint32(l0) <= 1114111 {
		goto ae
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = a3 - 1
j:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(aT+q<<1))))
	al = a4
	goto Y
ad:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU+int32(uint32(l0)>>5)&134217726))))
	q = aV + l0&63
	goto j
ae:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aW <= l0 {
		goto af
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+22)))
	if aY != 0 {
		goto ag
	}
	ac = 2040
ah:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(p+l0>>14<<1+ac))))
	ad = int32(*(*int16)(unsafe.Add(a, uint32(p+int32(uint32(l0)>>8)&62+aZ<<1))))
	ae = ad & 65535
	B = int32(uint32(l0) >> 4)
	af = B & 31
	if 0 <= ad {
		goto ai
	}
	C = 1
	ah = 2
	ai = p + ae&32767<<(uint(C)%32) + B&24<<(uint(C)%32) + int32(uint32(af)>>(uint(ah)%32))&6
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	aj = B & 7 << (uint(C) % 32)
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(ai+aj)+2)))
	ak = a1<<(uint(aj+ah)%32)&196608 | a2
aj:
	q = ak + l0&15
	goto j
af:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = aX - 2
	goto j
ag:
	ac = 128
	goto ah
ai:
	ag = 1
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(p+af<<(uint(ag)%32)+ae<<(uint(ag)%32)))))
	ak = a0
	goto aj
Z:
	E = 0
	*(*uint16)(unsafe.Add(a, uint32(l1+E))) = uint16(E)
	if am == -124 {
		ao = E
		goto ac
	}
	goto i
aa:
	an = -124
	goto ab
A:
	Fn26786(m, b+224, d)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto n
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	J = b + 24
	az = b + 20
	bv = *(*int32)(unsafe.Add(a, uint32(J)+8))
	v = int32(*(*int16)(unsafe.Add(a, uint32(J)+4)))
	if v < 0 {
		goto al
	}
	f = v >> 5
am:
	bw = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bw <= 0 {
		goto an
	}
	aA = f
ao:
	aB = aA
ap:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bA
	aC = aB
	goto H
B:
	F = b + 152
	s = b + 24
	aq = 0
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	if ar&1 != 0 {
		goto aq
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	if as&1 != 0 {
		t = aq
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(F)+8))
	at = base.I32_extend16_s(ar)
	if at < 0 {
		goto ar
	}
	G = at >> 5
as:
	bs = *(*int32)(unsafe.Add(a, uint32(s)+8))
	H = base.I32_extend16_s(as)
	if H < 0 {
		goto at
	}
	au = H >> 5
au:
	if G != au {
		t = aq
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if H&2 != 0 {
		goto av
	}
	av = bt
aw:
	bu = Fn26726(m, F, av, G)
	a = m.M
	t = base.B2i32(bu != 0)
k:
	if t&1 == 0 {
		goto ak
	}
	goto C
aq:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	t = bq
	goto k
ar:
	G = br
	goto as
at:
	au = bs
	goto au
av:
	av = b + 30
	goto aw
D:
	I = 0
	*(*uint16)(unsafe.Add(a, uint32(l1+I))) = uint16(I)
	if aw == -124 {
		ay = I
		goto G
	}
	goto g
E:
	ax = -124
	goto F
al:
	f = bv
	goto am
an:
	if l2 < 0 {
		goto p
	}
	if v&1 != 0 {
		goto p
	}
	h = *(*int32)(unsafe.Add(a, uint32(az)))
	if l2 == 0 {
		goto q
	}
	if h != 0 {
		goto q
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	aB = f
	goto ap
q:
	if f <= 0 {
		w = h
		goto l
	}
	if l2 < f {
		w = h
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if v&2 != 0 {
		goto ax
	}
	K = bx
ay:
	if K == h {
		w = h
		goto l
	}
	Fn26969(m, h, K, f)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(az)))
	w = by
l:
	bz = Fn26973(m, w, l2, f, l3)
	a = m.M
	aA = bz
	goto ao
ax:
	K = b + 30
	goto ay
}
func Fn27023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var a, s, F, t, n, G, u, o, H, v, w, f, g, x, k, p int32
	var I, q, J, y, h, j, z, A, B, r, K, C, L, D, c, i int32
	var N, l, E, d, e int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 244 < l3 {
		c = a
		goto a
	}
	if l2 == a {
		c = a
		goto a
	}
	if 240 <= l3 {
		goto f
	}
	if 224 <= l3 {
		goto g
	}
	if l3 < 194 {
		c = a
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l0+a))))
	D = (L ^ -128) & 255
	if 63 < uint32(D) {
		c = a
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = a + 1
	return l3<<6 + D - 12288
b:
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	return d
d:
	if l4 == -3 {
		goto h
	}
	E = -1
i:
	d = E
	e = l
	goto b
c:
	N = *(*int32)(unsafe.Add(b, uint32((i-a)<<2)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	return N
a:
	if l4 < 0 {
		l = c
		goto d
	}
	i = c
	goto c
f:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0+a))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(s)>>4))+uint32(_consts[165]))))
	t = l3 & 7
	if int32(uint32(F)>>(uint(t)%32))&1 == 0 {
		c = a
		goto a
	}
	n = a + 1
	if l2 == n {
		goto j
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0+n))))
	u = G ^ 128
	if 63 < uint32(u) {
		c = n
		goto a
	}
	o = a + 2
	if l2 == o {
		c = l2
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(o+l0))))
	v = (H ^ -128) & 255
	if 63 < uint32(v) {
		c = o
		goto a
	}
	w = s<<12&258048 | t<<18
	f = u<<6 | v | w
	g = a + 3
	if l4 <= 0 {
		d = f
		e = g
		goto b
	}
	if uint32(f) < 64976 {
		d = f
		e = g
		goto b
	}
	if uint32(f) < 65008 {
		i = g
		goto c
	}
	x = 65534
	if f&x != x {
		d = f
		e = g
		goto b
	}
	if uint32(w) < 1114112 {
		i = g
		goto c
	}
	d = f
	e = g
	goto b
j:
	c = l2
	goto a
e:
	l = a
	goto d
g:
	k = l3 & 15
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0+a))))
	if l4 != -2 {
		goto k
	}
	A = p ^ -128
	B = A & 255
	if 63 < uint32(B) {
		goto e
	}
	if base.B2i32(k == 0)&base.B2i32(uint32(A&255) < 32) != 0 {
		goto e
	}
	r = a + 1
	if r == l2 {
		l = l2
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(r+l0))))
	C = (K ^ -128) & 255
	if 63 < uint32(C) {
		l = r
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = a + 2
	return B<<6 | k<<12 | C
k:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[164]))))
	if int32(uint32(I)>>(uint(int32(uint32(p)>>5))%32))&1 == 0 {
		c = a
		goto a
	}
	q = a + 1
	if q == l2 {
		c = l2
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(q+l0))))
	y = (J ^ -128) & 255
	if 63 < uint32(y) {
		c = q
		goto a
	}
	h = p<<6&4032 | k<<12 | y
	j = a + 2
	if l4 <= 0 {
		d = h
		e = j
		goto b
	}
	if uint32(h) < 64976 {
		d = h
		e = j
		goto b
	}
	if uint32(h) < 65008 {
		i = j
		goto c
	}
	z = 65534
	if h&z == z {
		i = j
		goto c
	}
	d = h
	e = j
	goto b
h:
	E = 65533
	goto i
}
func Fn27407(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, aj, K, ak, L, al, am, an, ao, ap, aq, ar, as, at, au, r int32
	var s, f, g, h, i, N, t, O, P, Q, R, u, S, T, U, V int32
	var b, j, c, v, d, W, k, w, X, e, x, l, y, n, z, A int32
	var Y, Z, B, aa, C, D, o, E, ab, ac, F, p, q, ad, ae, G int32
	var H, I, af, ag, ah, ai int32
	J = 12
	aj = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	K = 8
	ak = *(*int32)(unsafe.Add(a, uint32(l1+K)))
	L = 4
	al = *(*int32)(unsafe.Add(a, uint32(l1+L)))
	am = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	an = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	ao = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	ap = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	aq = *(*int32)(unsafe.Add(a, uint32(l2+J)))
	ar = *(*int32)(unsafe.Add(a, uint32(l2+K)))
	as = *(*int32)(unsafe.Add(a, uint32(l2+L)))
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = at
	s = au
	f = 1797285236
	g = 2036477234
	h = 857760878
	i = 1634760805
	N = al
	t = ap
	O = ak
	P = aq
	Q = ar
	R = as
	u = ao
	S = aj
	T = an
	U = am
	V = 22
	for {
		b = 7
		j = base.I32_rotl(i+u, b) ^ P
		c = 9
		v = base.I32_rotl(j+i, c) ^ O
		d = 13
		W = base.I32_rotl(v+j, d) ^ u
		k = base.I32_rotl(f+t, b) ^ Q
		w = base.I32_rotl(k+f, c) ^ N
		X = base.I32_rotl(w+k, d) ^ t
		e = 18
		x = base.I32_rotl(X+w, e) ^ f
		l = U ^ base.I32_rotl(r+g, b)
		y = W ^ base.I32_rotl(x+l, b)
		n = S ^ base.I32_rotl(s+h, b)
		z = T ^ base.I32_rotl(n+h, c)
		A = base.I32_rotl(y+x, c) ^ z
		Y = base.I32_rotl(A+y, d) ^ l
		Z = base.I32_rotl(Y+A, e) ^ x
		B = base.I32_rotl(g+l, c) ^ R
		aa = base.I32_rotl(l+B, d) ^ r
		C = base.I32_rotl(aa+B, e) ^ g
		D = base.I32_rotl(C+n, b) ^ X
		o = base.I32_rotl(D+C, c) ^ v
		E = base.I32_rotl(o+D, d) ^ n
		ab = base.I32_rotl(E+o, e) ^ C
		ac = base.I32_rotl(n+z, d) ^ s
		F = base.I32_rotl(z+ac, e) ^ h
		p = base.I32_rotl(F+j, b) ^ aa
		q = base.I32_rotl(p+F, c) ^ w
		ad = base.I32_rotl(q+p, d) ^ j
		ae = base.I32_rotl(ad+q, e) ^ F
		G = base.I32_rotl(v+W, e) ^ i
		H = base.I32_rotl(G+k, b) ^ ac
		I = base.I32_rotl(H+G, c) ^ B
		af = base.I32_rotl(I+H, d) ^ k
		ag = base.I32_rotl(af+I, e) ^ G
		ah = 2
		ai = V - ah
		if uint32(ah) < uint32(ai) {
			r = p
			s = H
			f = Z
			g = ab
			h = ae
			i = ag
			N = q
			t = D
			O = o
			P = ad
			Q = af
			R = I
			u = y
			S = E
			T = A
			U = Y
			V = ai
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = E
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = o
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = q
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = p
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = Z
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ab
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = ae
	return
}
func Fn27464(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var S, r, T, U, V, W, X, s, t, u, v, k, c, w, x, y int32
	var z, A, Y, b, Z, B, aa, ab, ac, C, D, E, F, G, H int32
	var I, p, l, J, q, n, d, K, e, f, g, h, i, L, j, o int64
	var N, O, P, Q, R int64
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0+80))))
	if S != 0 {
		r = 0
	} else {
		r = 16777216
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	V = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	W = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	X = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	s = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	I = base.I64_extend_i32_u(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = base.I64_extend_i32_u(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = base.I64_extend_i32_u(v)
	k = 5
	J = base.I64_extend_i32_u(u * k)
	q = base.I64_extend_i32_u(t * k)
	n = base.I64_extend_i32_u(s * k)
	d = int64(*(*uint32)(unsafe.Add(a, uint32(l0))))
	c = l1
	K = l2
	w = X
	x = T
	y = U
	z = V
	A = W
	for {
		Y = *(*int32)(unsafe.Add(a, uint32(c+3)))
		b = 67108863
		e = base.I64_extend_i32_u(int32(uint32(Y)>>2)&b + A)
		Z = *(*int32)(unsafe.Add(a, uint32(c)))
		f = base.I64_extend_i32_u(Z&b + w)
		B = 6
		aa = *(*int32)(unsafe.Add(a, uint32(c+B)))
		g = base.I64_extend_i32_u(int32(uint32(aa)>>4)&b + z)
		ab = *(*int32)(unsafe.Add(a, uint32(c+9)))
		h = base.I64_extend_i32_u(int32(uint32(ab)>>(uint(B)%32)) + y)
		ac = *(*int32)(unsafe.Add(a, uint32(c+12)))
		i = base.I64_extend_i32_u(x + r + int32(uint32(ac)>>8))
		L = e*n + f*d + g*q + h*J + i*base.I64_extend_i32_u(v*k)
		j = 26
		o = 4294967295
		N = e*d + f*l + g*n + h*q + i*J + int64(uint64(L)>>(uint(j)%64))&o
		O = e*l + f*p + g*d + h*n + i*q + int64(uint64(N)>>(uint(j)%64))&o
		P = e*p + f*I + g*l + h*d + i*n + int64(uint64(O)>>(uint(j)%64))&o
		Q = e*I + f*base.I64_extend_i32_u(s) + g*p + h*l + i*d + int64(uint64(P)>>(uint(j)%64))&o
		C = base.I32_wrap_i64(int64(uint64(Q)>>(uint(j)%64)))*5 + base.I32_wrap_i64(L)&b
		D = int32(uint32(C)>>26) + base.I32_wrap_i64(N)&b
		E = base.I32_wrap_i64(O) & b
		F = base.I32_wrap_i64(P) & b
		G = base.I32_wrap_i64(Q) & b
		H = C & b
		R = K - 16
		if 15 < uint64(R) {
			c = c + 16
			K = R
			w = H
			x = G
			y = F
			z = E
			A = D
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = G
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = F
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = E
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = D
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = H
	return
}
func Fn27562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, ae, c, af, ag, ah, ai, aj, C, D, ak, E, al, F, am, G int32
	var an, H, ao, I, l, J, f, K, ap, L, aq, N, ar, O, as, P int32
	var at, Q, n, R, g, au, S, av, r, o, T, aw, ax, ay, az, U int32
	var aA, p, v, h, w, e, x, y, V, W, z, s, X, Y, aB, Z int32
	var aa, ab, aC, i, A, B, aD, aE, aF, aG, j, t, ac, aH, q, k int32
	var aI, u, aJ, aK, aL, ad, aM, b int32
	d = 0
	ae = m.G0
	c = ae - 48
	m.G0 = c
	if l4 != 0 {
		goto h
	}
i:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if ag != 36 {
		b = d
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l3+1))))
	if ah != 55 {
		b = d
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l3+2))))
	if ai != 36 {
		b = d
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l3+3))))
	C = Fn28008(m, 8389332, aj, 65)
	a = m.M
	if C == 0 {
		b = d
		goto a
	}
	D = c + 12
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l3+4))))
	E = Fn28008(m, 8389332, ak, 65)
	a = m.M
	if E == 0 {
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l3+5))))
	F = Fn28008(m, 8389332, al, 65)
	a = m.M
	if F == 0 {
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l3+6))))
	G = Fn28008(m, 8389332, am, 65)
	a = m.M
	if G == 0 {
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l3+7))))
	H = Fn28008(m, 8389332, an, 65)
	a = m.M
	if H == 0 {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l3+8))))
	I = Fn28008(m, 8389332, ao, 65)
	a = m.M
	if I == 0 {
		goto b
	}
	l = 8389332
	*(*int32)(unsafe.Add(a, uint32(D))) = (I-l)<<24 | (E - l | (F-l)<<6 | (G-l)<<12 | (H-l)<<18)
	f = l3 + 9
j:
	if f == 0 {
		b = d
		goto a
	}
	K = c + 8
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	L = Fn28008(m, 8389332, ap, 65)
	a = m.M
	if L == 0 {
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	N = Fn28008(m, 8389332, aq, 65)
	a = m.M
	if N == 0 {
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	O = Fn28008(m, 8389332, ar, 65)
	a = m.M
	if O == 0 {
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	P = Fn28008(m, 8389332, as, 65)
	a = m.M
	if P == 0 {
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	Q = Fn28008(m, 8389332, at, 65)
	a = m.M
	if Q == 0 {
		goto c
	}
	n = 8389332
	*(*int32)(unsafe.Add(a, uint32(K))) = (Q-n)<<24 | (L - n | (N-n)<<6 | (O-n)<<12 | (P-n)<<18)
	g = f + 5
k:
	if g == 0 {
		b = d
		goto a
	}
	au = Fn28022(m, g)
	a = m.M
	S = Fn28010(m, g, 36, au+1)
	a = m.M
	if S != 0 {
		goto l
	}
	av = Fn28022(m, g)
	a = m.M
	r = av
m:
	if l4 == 0 {
		b = d
		goto a
	}
	o = r + (g - l3)
	T = o + 45
	if 102 < uint32(T) {
		b = d
		goto a
	}
	if uint32(T) < uint32(r) {
		b = d
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = Fn27568(m, l0, l1, l2, g, r, int64(1)<<(uint(base.I64_extend_i32_u(C-8389332))%64), aw, ax, c+16, 32)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto n
	}
	if ay != 0 {
		b = d
		goto a
	}
	if o != 0 {
		goto o
	}
p:
	U = l4 + o
	aA = 36
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aA)
	v = 0
	w = o ^ -1 + 102
	x = U + 1
	p = v
	h = w
	e = x
q:
	y = p + 1
	V = 2
	W = p ^ 31
	if uint32(V) <= uint32(W) {
		goto r
	}
	z = W
s:
	s = y + z
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c+16+p))))
	Y = 0
	if z == Y {
		i = X
		A = Y
		goto e
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c+16+y))))
	Z = aB<<8 | X
	aa = p + 2
	if s == aa {
		i = Z
		A = 0
		goto e
	}
	ab = 16
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c+ab+aa))))
	i = aC<<(uint(ab)%32) | Z
	A = 1
e:
	B = 0
	if h == B {
		goto d
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(i&63)+uint32(_consts[182]))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aD)
	if h == 1 {
		goto d
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&63)+uint32(_consts[182]))))
	*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(aE)
	if s == y {
		j = e + 2
		goto f
	}
	if h == 2 {
		goto d
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>12)&63)+uint32(_consts[182]))))
	*(*uint8)(unsafe.Add(a, uint32(e+2))) = uint8(aF)
	if A == 0 {
		j = e + 3
		goto f
	}
	if h == 3 {
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>18))+uint32(_consts[182]))))
	*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(aG)
	j = e + 4
f:
	if j == 0 {
		goto d
	}
	if 31 < uint32(s) {
		t = j
		goto g
	}
	v = s
	w = h + e - j
	x = j
	p = v
	h = w
	e = x
	goto q
h:
	Fn27541(m, l4, 102)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		goto i
	}
n:
	return 0
a:
	m.G0 = c + 48
	return b
b:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = J
	f = J
	goto j
c:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = R
	g = R
	goto k
l:
	r = S - g
	goto m
o:
	base.MemoryCopy(m, l4, l3, o)
	goto p
g:
	ac = 16
	aH = m.G0
	q = aH - ac
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c + ac
	k = 0
t:
	aI = *(*int32)(unsafe.Add(a, uint32(q)+12))
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(aI+k))) = uint8(u)
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*uint8)(unsafe.Add(a, uint32(aJ+k+1))) = uint8(u)
	aK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*uint8)(unsafe.Add(a, uint32(aK+k+2))) = uint8(u)
	aL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*uint8)(unsafe.Add(a, uint32(aL+k+3))) = uint8(u)
	ad = k + 4
	if 32 != ad {
		k = ad
		goto t
	}
	if t == 0 {
		b = B
		goto a
	}
	if uint32(l4+102) <= uint32(t) {
		b = B
		goto a
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aM)
	b = l4
	goto a
u:
	t = 0
	goto g
r:
	z = V
	goto s
d:
	goto u
}
