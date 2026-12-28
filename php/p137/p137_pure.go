//go:build !arm64 && !amd64

package p137

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p136"
	"math"
	"unsafe"
)

func Fn718(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, z, b, A, n, B, h, C, D, o, p, E, F, i, q, r int32
	var G, e, H, I, s, J, c, K, f, L, t, N, O, P, Q, g int32
	var R, u, S, T, U, V, W, v, X, w, j, Y, k, Z int32
	var d, x, aa, y int64
	l = 0
	d = 0
	z = m.G0
	b = z - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if A != 1 {
		goto g
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 1 {
		goto h
	}
	p = l0 + 48
	E = Fn9627(m, p, b+32, b+8, b+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i != 0 {
		goto i
	}
	q = 9
j:
	if i != 0 {
		goto k
	}
	r = 13
l:
	Fn9525(m, q, 1, i, r, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
g:
	n = 1
	Fn9524(m, n, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 0
	Fn9525(m, 1, h, h, h, h)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto b
	}
a:
	return
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e-72))))
	if H == 0 {
		goto m
	}
	c = e - 56
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K != 0 {
		goto n
	}
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if V == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W
	aa = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = y
	if base.I32_wrap_i64(y) == 25637016 {
		goto p
	}
q:
	j = *(*int32)(unsafe.Add(a, uint32(e-44)))
	if j != 0 {
		goto r
	}
s:
	k = *(*int32)(unsafe.Add(a, uint32(e-40)))
	if k == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
h:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	goto e
i:
	q = 11
	goto j
k:
	r = 0
	goto l
m:
	Fn9622(m, b+8)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = 0
	Fn11869(m, s, 8915167, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
n:
	f = *(*int32)(unsafe.Add(a, uint32(e-44)))
	if f == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	t = L - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t == 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if O&-1008 != 0 {
		goto c
	}
	Fn11207(m, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	Fn9622(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e-40)))
	if g == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	u = R - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u == 0 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if T&-1008 != 0 {
		goto d
	}
	Fn11207(m, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	x = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	goto o
t:
	Fn11591(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
u:
	Fn11591(m, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
p:
	v = Fn9469(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, v, w, int32(156))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	goto q
r:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Y + 1
	goto s
}
func Fn1458(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, N, b, s, t, O, c, P, u, Q, v, f, R, w, x, S int32
	var i, e, T, y, U, z, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, A, j, B, k, l, ag, g, ah, C, n, D, o, E, d, ai int32
	var F, aj, G, ak, al, am, an, ao, ap, aq, ar, as, at, au, H, p int32
	var I, q, J, K, r, av, aw, ax, L, ay int32
	h = 0
	N = m.G0
	b = N - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s == h {
		c = h
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		c = h
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	c = O
c:
	if l1 < 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	Fn1453(m, b+4, l0, c, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if u != 0 {
		l = u
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch Q - 9 {
	case 0, 4:
		goto m
	default:
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = S
n:
	if i == 0 {
		goto b
	}
	e = i
e:
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if T != 1 {
		goto f
	}
	y = Fn12483(m, e, 8513853, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if y != 0 {
		goto o
	}
p:
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if af != 1 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if A != 0 {
		e = A
		goto e
	}
f:
	j = e
q:
	B = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if B != 0 {
		e = B
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if k == c {
		goto b
	}
	if k != 0 {
		j = k
		goto q
	}
g:
	L = 0
	Fn11869(m, L, 9223788, L)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
r:
	m.G0 = b + 16
	return
a:
	return
d:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < ag {
		goto s
	}
	r = l
t:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn1506(m, r, l2, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn1454(m, l0, r, l1, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto r
m:
	if c == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v == 0 {
		goto h
	}
	f = v
u:
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if R == 1 {
		goto v
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if w != 0 {
		f = w
		goto u
	}
h:
	x = 0
w:
	i = x
	goto n
v:
	x = f
	goto w
o:
	z = Fn398(m, y, b+14)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+25)))
	aa = Fn1579(m, W, z, base.B2i32(Z<<8 == 256))
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if ac == 1 {
		goto x
	}
y:
	if aa != 0 {
		l = e
		goto d
	}
	goto p
x:
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[ad].(func(*base.Module, int32))(m, z)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto y
s:
	g = l
z:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ah == 1 {
		goto A
	}
B:
	n = g
C:
	D = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if D != 0 {
		E = D
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if o == c {
		goto b
	}
	if o != 0 {
		n = o
		goto C
	}
	goto g
D:
	r = d
	goto t
i:
	d = E
j:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ai != 1 {
		goto k
	}
	F = Fn12483(m, d, 8513853, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if F != 0 {
		goto E
	}
F:
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if au != 1 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if H != 0 {
		d = H
		goto j
	}
k:
	p = d
G:
	I = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if I != 0 {
		d = I
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if q == c {
		goto b
	}
	if q != 0 {
		p = q
		goto G
	}
	goto g
A:
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if C != 0 {
		E = C
		goto i
	}
	goto B
H:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J - K
	if K < J {
		g = d
		goto z
	}
	goto D
E:
	G = Fn398(m, F, b+15)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+25)))
	ap = Fn1579(m, al, G, base.B2i32(ao<<8 == 256))
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if ar == 1 {
		goto I
	}
l:
	if ap != 0 {
		goto H
	}
	goto F
I:
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[as].(func(*base.Module, int32))(m, G)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn1760(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, i, a, g, h, j, r, k, l, n, o, p, q, f, c, d int32
	e = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if uint32(l1) <= uint32(i) {
		c = i
		d = e
		goto a
	}
	a = i
d:
	g = a + 1
	h = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if h != 92 {
		goto e
	}
	if l1 == g {
		c = g
		d = e
		goto a
	}
	j = a + 2
	r = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	switch r - 34 {
	case 0, 13, 58, 64, 68, 76, 80, 82:
		f = j
		goto b
	default:
		c = j
		d = e
	case 83:
		goto f
	}
a:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	return d
g:
	c = f
	d = e
	goto a
b:
	if uint32(f) < uint32(l1) {
		a = f
		goto d
	}
	goto g
h:
	c = g
	d = 1
	goto a
e:
	if h == 0 {
		goto i
	}
	if h == 34 {
		goto h
	}
	f = g
	goto b
i:
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	return h
f:
	if l1-j < 4 {
		goto j
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if 245 < uint32((k-58)&255) {
		goto c
	}
	switch k - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto c
	default:
		c = a + 3
		d = e
		goto a
	}
j:
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	return 0
c:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	if 245 < uint32((l-58)&255) {
		goto k
	}
	switch l - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		c = a + 4
		d = e
		goto a
	}
k:
	n = a + 5
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+4)))
	if 245 < uint32((o-58)&255) {
		goto l
	}
	switch o - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		c = n
		d = e
		goto a
	}
l:
	p = a + 6
	q = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if 245 < uint32((q-58)&255) {
		goto m
	}
	switch q - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		f = p
		goto b
	default:
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = a + 6
	return 0
m:
	f = p
	goto b
}
func Fn1916(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, b, J, t, K, e, L, f, c, N, O, g, P, u, Q, j int32
	var k, v, w, x, h, y, i, z, R, l, S, n, T, U, V, W int32
	var A, X, Y, Z, o, aa, ab, ac, ad, B, ae, p, af, ag, ah, ai int32
	var C, aj, q, ak, al, am, an, D, ao, r, ap, E, aq, ar, F, as int32
	var at, s, au, d, av, G, H, aw, ax, ay, az int32
	I = m.G0
	b = I - 32
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != 6 {
		goto i
	}
	f = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 8 {
		goto j
	}
	l = c
k:
	if l != 0 {
		goto l
	}
	Fn9525(m, 9, 1, 0, 18, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
i:
	t = 6
	Fn9524(m, t, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = 0
	Fn9525(m, 1, e, e, e, e)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto b
	}
a:
	return
e:
	o = l0 + 80
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aa == 4 {
		goto m
	}
	ac = Fn9548(m, o, b+24, 3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto f
	}
	B = 0
	Fn9525(m, 9, 3, B, B, o)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
l:
	Y = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9525(m, 3, 1, Y+16, 0, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
c:
	n = l0 - -64
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if T == 4 {
		goto n
	}
	V = Fn9548(m, n, b+28, 2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto e
	}
	A = 0
	Fn9525(m, 9, 2, A, A, n)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
j:
	if c == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if g == c {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if P&1 != 0 {
		goto o
	}
	x = g
p:
	h = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = base.B2i32(h == c)
	if h == c {
		i = y
		goto d
	}
	if h != 0 {
		x = h
		goto p
	}
	i = y
d:
	z = i
q:
	if z != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	l = R
	goto k
o:
	u = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if u == 0 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+288))
	j = Q
	k = u - 1
s:
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	w = base.B2i32(v == c)
	if v == c {
		i = w
		goto d
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto s
	}
	i = w
	goto d
r:
	z = 0
	goto q
n:
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = U
	goto e
f:
	p = l0 + 96
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if af == 4 {
		goto t
	}
	ah = Fn9548(m, p, b+20, 4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto g
	}
	C = 0
	Fn9525(m, 9, 4, C, C, p)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
m:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	goto f
g:
	q = l0 + 112
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ak == 4 {
		goto u
	}
	am = Fn9548(m, q, b+16, 5)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
	D = 0
	Fn9525(m, 9, 5, D, D, q)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
t:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	goto g
h:
	r = l0 + 128
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if ap == 4 {
		goto v
	}
	aq = Fn9548(m, r, b+12, 6)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = at
x:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(au-8)))
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	if av != 0 {
		goto y
	}
	H = s
z:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
	az = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn2119(m, d, aw, ax, ay, az, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
u:
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	goto h
v:
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	s = E
	goto x
w:
	F = 0
	Fn9525(m, 9, 6, F, F, r)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3]))) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4]))) = s
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2]))) = 1
	G = -7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	H = G
	goto z
}
func Fn1979(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, p, b, aj, q, ak, E, al, w, F, c, d, am, an, ao, ap int32
	var g, aq, ar, h, as, at, r, au, av, aw, ax, ay, az, G, aA, aB int32
	var aC, aD, aE, k, x, s, aF, aG, aH, aI, aJ, aK, H, aL, aM, aN int32
	var aO, aP, l, I, J, K, y, L, N, aQ, aR, aS, z, O, P, Q int32
	var aT, R, A, S, T, U, aU, e, V, B, f, aV, aW, aX, aY, i int32
	var aZ, a0, j, a1, a2, t, a3, a4, a5, a6, a7, a8, W, a9, ba, bb int32
	var bc, bd, n, X, u, be, bf, bg, bh, bi, bj, Y, bk, bl, bm, bn int32
	var bo, o, Z, aa, ab, bp, C, ac, ad, ae, v int32
	var bq, af, br, ag, bs, ah, bt, ai int64
	_, _, _, _ = am, ao, aV, aX
	D = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p|b == D {
		goto h
	}
	if p <= b {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, _consts[5])) = base.I64_extend_i32_u(aj - 1)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ak != 0 {
		goto j
	}
	if q <= 0 {
		v = 1
		goto g
	}
	U = p - b
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = 0
	V = q
	B = aU
k:
	if 0 < B {
		goto l
	}
	C = V
	ac = B
m:
	ad = 1
	ae = e + ad
	if ae < C {
		e = ae
		V = C
		B = ac
		goto k
	}
	v = ad
g:
	return v
h:
	return 1
i:
	return 0
j:
	if q <= 0 {
		v = 1
		goto g
	}
	E = p - b
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = al
	F = q
	c = D
n:
	if 0 < w {
		goto o
	}
	R = w
	A = F
p:
	S = 1
	T = c + S
	if T < A {
		w = R
		F = A
		c = T
		goto n
	}
	v = S
	goto g
o:
	d = 0
q:
	am = 25709960
	bq = *(*int64)(unsafe.Add(a, _consts[5]))
	af = bq*6364136223846793005 + 1
	*(*int64)(unsafe.Add(a, _consts[5])) = af
	an = base.I32_rem_s(base.I32_wrap_i64(int64(uint64(af)>>33)), E)
	ao = 25709960
	br = *(*int64)(unsafe.Add(a, _consts[5]))
	ag = br*6364136223846793005 + 1
	*(*int64)(unsafe.Add(a, _consts[5])) = ag
	ap = base.I32_rem_s(base.I32_wrap_i64(int64(uint64(ag)>>33)), E)
	g = b + c + ap
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	if g < aq {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if ar < g {
		goto a
	}
	h = d + b + an
	as = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	if h < as {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	if at < h {
		goto a
	}
	r = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	if c < au {
		k = r
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if av < c {
		k = r
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	if d < aw {
		k = r
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	if ax < d {
		k = r
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if ay != 0 {
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+c<<2)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD+d))))
	k = aE
b:
	x = k
s:
	s = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	if g < aF {
		l = s
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if aG < g {
		l = s
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	if h < aH {
		l = s
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	if aI < h {
		l = s
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if aJ != 0 {
		goto t
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+g<<2)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+h))))
	l = aP
c:
	I = l
u:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J == 0 {
		goto a
	}
	K = 0
	y = K
	L = K
	N = J
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+y)))
	if aR == x {
		goto w
	}
	z = N
x:
	O = L + 1
	if uint32(O) < uint32(z) {
		y = y + 4
		L = O
		N = z
		goto v
	}
a:
	P = d + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if P < Q {
		d = P
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = Q
	A = aT
	goto p
r:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	G = 2
	aA = *(*int32)(unsafe.Add(a, uint32(az+c<<(uint(G)%32))))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+d<<(uint(G)%32))))
	x = aB
	goto s
t:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	H = 2
	aL = *(*int32)(unsafe.Add(a, uint32(aK+g<<(uint(H)%32))))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+h<<(uint(H)%32))))
	I = aM
	goto u
w:
	Fn2115(m, l0, h, g, x)
	a = m.M
	Fn2115(m, l0, d, c, I)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = aS
	goto x
l:
	f = 0
y:
	aV = 25709960
	bs = *(*int64)(unsafe.Add(a, _consts[5]))
	ah = bs*6364136223846793005 + 1
	*(*int64)(unsafe.Add(a, _consts[5])) = ah
	aW = base.I32_rem_s(base.I32_wrap_i64(int64(uint64(ah)>>33)), U)
	aX = 25709960
	bt = *(*int64)(unsafe.Add(a, _consts[5]))
	ai = bt*6364136223846793005 + 1
	*(*int64)(unsafe.Add(a, _consts[5])) = ai
	aY = base.I32_rem_s(base.I32_wrap_i64(int64(uint64(ai)>>33)), U)
	i = e + b + aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	if i < aZ {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if a0 < i {
		goto d
	}
	j = f + b + aW
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	if j < a1 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	if a2 < j {
		goto d
	}
	t = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	if e < a3 {
		n = t
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if a4 < e {
		n = t
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	if f < a5 {
		n = t
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	if a6 < f {
		n = t
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if a7 != 0 {
		goto z
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+e<<2)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc+f))))
	n = bd
e:
	X = n
A:
	u = 0
	be = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	if i < be {
		o = u
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if bf < i {
		o = u
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	if j < bg {
		o = u
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	if bh < j {
		o = u
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if bi != 0 {
		goto B
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+i<<2)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn+j))))
	o = bo
f:
	Z = o
C:
	Fn2115(m, l0, j, i, X)
	a = m.M
	Fn2115(m, l0, f, e, Z)
	a = m.M
d:
	aa = f + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aa < ab {
		f = aa
		goto y
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = bp
	ac = ab
	goto m
z:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	W = 2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+e<<(uint(W)%32))))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+f<<(uint(W)%32))))
	X = ba
	goto A
B:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	Y = 2
	bk = *(*int32)(unsafe.Add(a, uint32(bj+i<<(uint(Y)%32))))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+j<<(uint(Y)%32))))
	Z = bl
	goto C
}
func Fn3386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, t, h, u, v, w, x, y, i, z, A, B, j, C, D int32
	var b, E, F, G, H, I, J, K, g, L, k, N, O, l, P, n int32
	var o, Q, R, p, S, T, c, U, V, W, X, Y, q, Z, d, aa int32
	var e, f int64
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < 0 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch t {
	case 0:
		goto e
	default:
	case 9, 10, 12, 13, 32:
		goto c
	case 34:
		goto f
	case 39:
		goto g
	case 62:
		goto h
	}
i:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, X, l1, 26)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2533
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(q)+44))
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = Z | 4
	d = l1
b:
	aa = m.G0
	m.G0 = aa + 32
	return d
d:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = l1 + 1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2535
	goto c
e:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if H != 1 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3114(m, I, J, 14)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = *(*int32)(unsafe.Add(a, uint32(g)+44))
	k = L | 4
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = k
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if N&16 != 0 {
		goto j
	}
	Fn3365(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	P = *(*int32)(unsafe.Add(a, uint32(l)+44))
	n = l
	o = P
k:
	if o&1 != 0 {
		goto l
	}
	p = n
m:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, l0, p, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c == 0 {
		goto n
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	W = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = W
	d = l2
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = u | 4
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, v, l1, 23)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if x&16 == 0 {
		goto o
	}
p:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+44)))
	if z&1 != 0 {
		goto q
	}
	j = i
r:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
	if b == 0 {
		goto s
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	G = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = G
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2536
	goto c
a:
	return 0
o:
	Fn3365(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto p
q:
	Fn3366(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = B
	goto r
s:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if F == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		d = l2
		goto b
	}
	d = l2
	goto b
j:
	n = g
	o = k
	goto k
l:
	Fn3366(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = R
	goto m
n:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if V == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		d = l2
		goto b
	}
	d = l2
	goto b
}
func Fn4773(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, q, b, r, s, t, u, v, w, g, x, y, h, d, z, i int32
	var A, B, C, D, E, j, F, G, c, k, H, I, J, K, L, N int32
	var O, P, Q, l, n, f, R, S, o, T, p, U, V, W, X, Y int32
	var Z, aa, ab, ac int64
	_, _, _, _, _ = A, F, J, O, U
	e = 0
	q = m.G0
	b = q - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 76
	s = Fn9556(m, r, 8622588, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(g)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	h = g - y
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	if d == 0 {
		goto i
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if C != 1 {
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+228)))
	if D&128 != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[13]))
	j = 0
	F = Fn10001(m, E, j, 8401616, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
a:
	return
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 72
	v = Fn9560(m, u, 9041114, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	goto h
i:
	z = *(*int32)(unsafe.Add(a, _consts[13]))
	i = 0
	A = Fn10001(m, z, i, 8490495, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch k {
	case 0:
		goto c
	default:
	case 14:
		goto j
	case 15:
		goto k
	}
e:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	l = base.B2i32(Q == 47)
	n = k - l
	if uint32(n) < 5 {
		goto c
	}
	f = c + 16 + l
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	if R^1634234414|(S^114) != 0 {
		goto c
	}
	if n == 5 {
		goto f
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if o == 92 {
		goto f
	}
	if o != 47 {
		goto c
	}
f:
	T = *(*int32)(unsafe.Add(a, _consts[13]))
	p = 0
	U = Fn10001(m, T, p, 8396689, p)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4774(m, h, c, W, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
k:
	ab = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ac = *(*int64)(unsafe.Add(a, uint32(c+23)))
	if ab^7809575397144162350|(ac^8392585648458000748) != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int32)(unsafe.Add(a, _consts[13]))
	O = Fn10001(m, N, 0, 8556245, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
j:
	Z = *(*int64)(unsafe.Add(a, uint32(c)+16))
	aa = *(*int64)(unsafe.Add(a, uint32(c+22)))
	if Z^8391102699028377646|(aa^8099847274348508275) != 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	I = *(*int32)(unsafe.Add(a, _consts[13]))
	J = Fn10001(m, I, 0, 8989515, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4963(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, aG, aH, aI, aJ, c, g, k, l, n, o, p, q, r, aK, s int64
	var t, u, v, aq, w, ar, x, y, z, as, d, h, A, B, C, D int64
	var E, F, G, aL, H, I, J, K, at, L, au, N, O, P, av, e int64
	var i, Q, R, S, T, U, V, W, aM, X, Y, Z, aa, aw, ab, ax int64
	var ac, ad, ae, ay, f, j, af, ag, ah, ai, aj, ak, al, aN, am, an int64
	var ao, ap, az, aA, aB, aC, aD, aE, aF int64
	b = 0
	aG = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	aH = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	aI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	c = aI
	g = aJ
	k = b
	l = b
	n = aG
	o = aH
	p = b
	q = b
	r = b
	for {
		aK = *(*int64)(unsafe.Add(a, uint32(l1)))
		if base.I32_wrap_i64(int64(uint64(aK)>>(uint(k)%64))&1) != 0 {
			s = l ^ n
			t = o ^ p
			u = c ^ q
			v = g ^ r
		} else {
			s = l
			t = p
			u = q
			v = r
		}
		aq = c ^ n
		w = base.I64_rotl(aq, int64(45))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = w
		ar = g ^ o
		x = ar ^ c<<17
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = x
		y = g ^ aq
		*(*int64)(unsafe.Add(a, uint32(l0))) = y
		z = c ^ ar
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
		as = k + 1
		if as != 64 {
			c = z
			g = y
			k = as
			l = s
			n = w
			o = x
			p = t
			q = u
			r = v
			continue
		}
		break
		break
	}
	d = z
	h = y
	A = 0
	B = s
	C = w
	D = x
	E = t
	F = u
	G = v
	for {
		aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		if base.I32_wrap_i64(int64(uint64(aL)>>(uint(A)%64))&1) != 0 {
			H = B ^ C
			I = D ^ E
			J = d ^ F
			K = h ^ G
		} else {
			H = B
			I = E
			J = F
			K = G
		}
		at = d ^ C
		L = base.I64_rotl(at, int64(45))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = L
		au = h ^ D
		N = au ^ d<<17
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = N
		O = h ^ at
		*(*int64)(unsafe.Add(a, uint32(l0))) = O
		P = d ^ au
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
		av = A + 1
		if av != 64 {
			d = P
			h = O
			A = av
			B = H
			C = L
			D = N
			E = I
			F = J
			G = K
			continue
		}
		break
		break
	}
	e = P
	i = O
	Q = 0
	R = H
	S = L
	T = N
	U = I
	V = J
	W = K
	for {
		aM = *(*int64)(unsafe.Add(a, uint32(l1)+16))
		if base.I32_wrap_i64(int64(uint64(aM)>>(uint(Q)%64))&1) != 0 {
			X = R ^ S
			Y = T ^ U
			Z = e ^ V
			aa = i ^ W
		} else {
			X = R
			Y = U
			Z = V
			aa = W
		}
		aw = e ^ S
		ab = base.I64_rotl(aw, int64(45))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ab
		ax = i ^ T
		ac = ax ^ e<<17
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ac
		ad = i ^ aw
		*(*int64)(unsafe.Add(a, uint32(l0))) = ad
		ae = e ^ ax
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
		ay = Q + 1
		if ay != 64 {
			e = ae
			i = ad
			Q = ay
			R = X
			S = ab
			T = ac
			U = Y
			V = Z
			W = aa
			continue
		}
		break
		break
	}
	f = ae
	j = ad
	af = 0
	ag = X
	ah = ab
	ai = ac
	aj = Y
	ak = Z
	al = aa
	for {
		aN = *(*int64)(unsafe.Add(a, uint32(l1)+24))
		if base.I32_wrap_i64(int64(uint64(aN)>>(uint(af)%64))&1) != 0 {
			am = ag ^ ah
			an = ai ^ aj
			ao = f ^ ak
			ap = j ^ al
		} else {
			am = ag
			an = aj
			ao = ak
			ap = al
		}
		az = f ^ ah
		aA = base.I64_rotl(az, int64(45))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aA
		aB = j ^ ai
		aC = aB ^ f<<17
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aC
		aD = j ^ az
		*(*int64)(unsafe.Add(a, uint32(l0))) = aD
		aE = f ^ aB
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
		aF = af + 1
		if aF != 64 {
			f = aE
			j = aD
			af = aF
			ag = am
			ah = aA
			ai = aC
			aj = an
			ak = ao
			al = ap
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = am
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = an
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	return
}
func Fn5019(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5362(m, l0, b, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5463(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5020(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5363(m, l0, b, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5463(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5021(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5361(m, l0, b, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5463(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5036(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5349(m, l0, b, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5490(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3822
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5038(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5351(m, l0, b, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5463(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5041(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5352(m, l0, b, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5463(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5060(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5359(m, l0, b, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5465(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3825
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5061(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5310(m, l0, b, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5463(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5063(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5368(m, l0, b, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5463(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5067(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5370(m, l0, b, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5463(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5078(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5371(m, l0, b, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5463(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5083(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5340(m, l0, b, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5463(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5086(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5373(m, l0, b, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5539(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3821
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5112(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5416(m, l0, b, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5463(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5119(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5319(m, l0, 9130666, c, c+4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5486(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3820
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5120(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5319(m, l0, 9081775, c, c+4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5486(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3820
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5129(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5316(m, l0, b, 9130659, c, c+4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5486(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3820
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5131(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5343(m, l0, b, 9027515, c, c+4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5486(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3820
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5132(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5343(m, l0, b, 9012756, c, c+4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5539(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3821
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5134(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5350(m, l0, b, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5490(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3822
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5155(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5378(m, l0, b, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5483(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3826
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5190(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5396(m, l0, b, 9029665, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5465(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3825
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5191(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5396(m, l0, b, 9029654, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5465(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3825
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5192(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5392(m, l0, b, 9078188, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5465(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3825
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5193(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5392(m, l0, b, 9078174, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5465(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3825
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5194(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5392(m, l0, b, 9109464, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5465(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3825
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5195(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5392(m, l0, b, 9109451, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5465(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3825
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5196(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5392(m, l0, b, 9019377, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5465(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3825
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5197(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5376(m, l0, b, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5498(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3852
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5204(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5312(m, l0, b, 9090922, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5463(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5213(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5329(m, l0, 9099054, c, c+4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5486(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3820
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5214(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5329(m, l0, 9099199, c, c+4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5486(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3820
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5215(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5382(m, l0, b, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5500(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3855
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5220(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5316(m, l0, b, 9026865, c, c+4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5463(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5222(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5338(m, l0, b, 9082827, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5554(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3858
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5223(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5338(m, l0, b, 9066308, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5554(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3858
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5224(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5338(m, l0, b, 9134866, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5554(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3858
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5225(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5338(m, l0, b, 9066316, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5554(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3858
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5226(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5325(m, l0, b, 9082033, c, c+4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5554(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3858
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5227(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5325(m, l0, b, 9066299, c, c+4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5554(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3858
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5229(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5318(m, l0, b, 9064189, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5490(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3822
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5231(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5318(m, l0, b, 9093268, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5490(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3822
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5259(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5398(m, l0, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5519(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3862
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5270(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5339(m, l0, b, 9091051, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5453(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3834
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5271(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5339(m, l0, b, 9041162, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5465(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3825
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5273(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5386(m, l0, b, 9037143, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5465(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3825
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5274(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5386(m, l0, b, 9066265, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5465(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3825
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5275(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5389(m, l0, b, 9061168, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5465(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3825
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5276(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5389(m, l0, b, 9066278, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5465(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3825
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5277(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5390(m, l0, b, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5512(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3863
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5280(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5422(m, l0, b, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5488(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3845
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5281(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5318(m, l0, b, 9118589, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5463(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5282(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5318(m, l0, b, 9076649, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5463(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5283(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5318(m, l0, b, 9067199, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5528(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3864
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5284(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5311(m, l0, b, 9061186, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5539(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3821
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5288(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5311(m, l0, b, 9076824, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5463(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5289(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5425(m, l0, b, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5533(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3866
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5291(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5424(m, l0, b, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5532(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3867
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5294(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5409(m, l0, b, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5525(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3868
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5299(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5318(m, l0, b, 9073880, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5463(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5301(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5402(m, l0, b, 9114374, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5521(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3871
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5304(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5402(m, l0, b, 9114391, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5521(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3871
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5851(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, D, b, f, k, n, E, g, o, F, p, q, r, s, t, G int32
	var e, l, H, I, u, v, h, w, J, i, K, L, N, O, c, P int32
	var x, Q, y, R, z, S, T, U, V, A, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, d, ag, ah, ai, B, aj, C, ak, al, am int32
	_ = Z
	j = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k == j {
		goto f
	}
	g = k - 1
	o = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if F&8 == 0 {
		goto g
	}
	if g != 0 {
		goto h
	}
	p = 1
i:
	q = 10
	r = o
	s = p
j:
	t = 0
	Fn9525(m, q, s, t, t, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
g:
	e = f - 83312
	l = Fn5837(m, e, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l < 0 {
		goto k
	}
	Fn5440(m, b, g, 9067433, 4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(f-83304))) = uint16(u)
	if u < g {
		goto l
	}
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U)+120)))
	if V == 1 {
		goto n
	}
	A = 36
o:
	W = Fn5909(m, e, l, S, T, A)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W < 0 {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+120)))
	if ae != 1 {
		goto q
	}
	d = Fn9459(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(d))) = 4254
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+172)))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ai)
	B = f - 17756
	aj = *(*int32)(unsafe.Add(a, uint32(B)))
	if aj == 0 {
		goto r
	}
	C = f - 17752
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(C))) = d
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
f:
	n = 1
	Fn9524(m, n, -1)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		q = n
		r = j
		s = j
		goto j
	}
a:
	return
h:
	p = k
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	if g != 0 {
		goto s
	}
	v = 0
t:
	h = v
	w = g
u:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if J == 6 {
		goto v
	}
	N = Fn11646(m, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
e:
	Fn5479(m, b, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x&64 != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	y = Q - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto c
	}
	if x&128 != 0 {
		goto w
	}
	Fn9438(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	z = w - 1
	if z != 0 {
		h = h + 16
		w = z
		goto u
	}
	goto m
s:
	v = l0 - -64
	goto t
v:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if K&64 != 0 {
		c = i
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = L + 1
	c = i
	goto e
w:
	Fn27978(m, c)
	a = m.M
	goto c
n:
	A = 43
	goto o
p:
	Y = *(*int32)(unsafe.Add(a, _consts[15]))
	Z = Fn9980(m, Y, 8851108, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	Fn5961(m, l0, l1, e, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(B))) = d
	*(*int32)(unsafe.Add(a, uint32(f-17752))) = d
	goto d
}
func Fn6211(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, h, I, ag, ah, J, ai, aj, K, ak, i, al, j, k, b, am int32
	var w, l, an, L, ao, x, y, N, O, P, n, Q, o, R, ap, e int32
	var aq, p, ar, as, at, au, av, q, aw, c, r, S, ax, d, ay, T int32
	var U, az, aA, z, A, aB, V, B, W, s, t, aC, X, aD, aE, Y int32
	var C, Z, D, u, aF, E, aG, aH, aI, aJ, f, aK, aL, aM, aN, F int32
	var aO, aa, aP, aQ, ab, ac, g, aR, aS, v, G, aT, ad, aU, aV, aW int32
	var aX, aY, ae, aZ, af, a0 int32
	_ = az
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(H-16)))
	if h == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aj != 1 {
		goto k
	}
	j = l0 + 48
	k = H - 12
	b = *(*int32)(unsafe.Add(a, uint32(k)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if am == 8 {
		goto l
	}
	E = b
m:
	if E == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Fn9525(m, 3, 1, aH+16, 0, j)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	return
b:
	return
j:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	if I != 0 {
		goto o
	}
p:
	J = 0
	Fn11869(m, J, 8491073, J)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	return
o:
	ag = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ah = *(*int32)(unsafe.Add(a, _consts[17]))
	if ag == ah {
		goto b
	}
	goto p
a:
	return
k:
	K = 1
	Fn9524(m, K, K)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	i = 0
	Fn9525(m, 1, i, i, i, i)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	return
c:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	aM = Fn6209(m, f, aK, aL, c, 8656587)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == -1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(F)+19)))
	if aO&2 == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(F)+176))
	if aa == 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, _consts[18]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+aa)))
	ab = aQ
q:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	g = c + ac
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if aR&4 == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	v = aS + (ac-32)&-16
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	aT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if ad&65280 != 0 {
		goto r
	}
s:
	aV = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= aW {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aY = Fn11325(m, 25636660, aX)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)+44))
	af = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(ae)+44)) = af
	if base.B2i32(af == 0) == 0 {
		goto b
	}
	Fn11494(m, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	f = aJ
	goto c
l:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if b == 0 {
		e = w
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if l == b {
		e = w
		goto g
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if an&1 != 0 {
		goto u
	}
	P = l
v:
	n = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Q = base.B2i32(n == b)
	if n == b {
		o = Q
		goto d
	}
	if n != 0 {
		P = n
		goto v
	}
	o = Q
d:
	R = o
w:
	if R == 0 {
		goto x
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	e = ap
g:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aq&-1073741824 == 1073741824 {
		goto y
	}
	c = e
z:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if S == ax {
		f = r
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if r != 0 {
		goto A
	}
B:
	T = S + 88
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if U == 0 {
		goto C
	}
	z = U
D:
	A = *(*int32)(unsafe.Add(a, uint32(T)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = *(*int32)(unsafe.Add(a, uint32(A+(aB|z)<<2)))
	if V == -1 {
		goto E
	}
	B = V + A
	W = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if W == d {
		D = B
		goto h
	}
	s = B
	t = W
F:
	aC = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aC != z {
		goto e
	}
	if t == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if X != aD {
		goto e
	}
	aE = Fn27942(m, t+16, d+16, X)
	a = m.M
	if aE == 0 {
		D = s
		goto h
	}
e:
	Y = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if Y == -1 {
		goto G
	}
	C = Y + A
	Z = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if Z != d {
		s = C
		t = Z
		goto F
	}
	D = C
h:
	u = D
i:
	if u != 0 {
		goto t
	}
	f = 0
	goto c
x:
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	E = aF
	goto m
u:
	L = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if L == 0 {
		goto H
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)+288))
	x = ao
	y = L - 1
I:
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	O = base.B2i32(N == b)
	if N == b {
		o = O
		goto d
	}
	if y != 0 {
		x = x + 4
		y = y - 1
		goto I
	}
	o = O
	goto d
H:
	R = 0
	goto w
y:
	p = e
J:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(p)+15)))
	if ar&64 != 0 {
		goto K
	}
	q = p
L:
	aw = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aw&-1073741824 == 1073741824 {
		p = q
		goto J
	}
	c = q
	goto z
K:
	as = *(*int32)(unsafe.Add(a, uint32(p)+8))
	at = Fn11325(m, 25636660, as)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	q = av
	goto L
A:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if ay&4 != 0 {
		f = r
		goto c
	}
	goto B
C:
	az = Fn11765(m, d)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = aA
	goto D
E:
	u = 0
	goto i
G:
	u = 0
	goto i
n:
	Fn9525(m, 9, 1, 0, 18, j)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	return
f:
	ab = F + 32
	goto q
r:
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aU + 1
	goto s
}
func Fn7889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var W, b, c, d, q, r, k, e, X, s, Y, t, Z, u, aa, l int32
	var v, g, w, ab, x, y, h, i, z, A, ac, ad, B, C, ae, af int32
	var n, D, E, F, G, ag, ah, H, I, o, f, J, ai, aj, K, L int32
	var ak, al, N, O, am, an, P, Q, ao, ap, p, R, S, j, T, aq int32
	var ar, U, V int32
	W = m.G0
	b = W - 256
	m.G0 = b
	switch l4 {
	case 0:
		goto a
	case 1:
		goto b
	default:
	}
	base.MemoryFill(m, b, int32(0), int32(256))
	h = l2
	i = l3
	z = l4 & -2
c:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ad = ac - A
	*(*uint8)(unsafe.Add(a, uint32(b+A))) = uint8(ad)
	B = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h+B))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i+B))))
	af = ae - C
	*(*uint8)(unsafe.Add(a, uint32(b+C))) = uint8(af)
	n = 2
	D = h + n
	E = i + n
	F = z - n
	if F != 0 {
		h = D
		i = E
		z = F
		goto c
	}
	if l4&1 != 0 {
		goto d
	}
e:
	if l1 == 0 {
		goto a
	}
	H = l1 & 3
	I = 0
	if 4 <= uint32(l1) {
		goto f
	}
	R = I
g:
	S = H
	j = l0 + R
h:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	ar = aq + T
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ar)
	U = 1
	V = S - U
	if V != 0 {
		S = V
		j = j + U
		goto h
	}
a:
	m.G0 = b + 256
	return
b:
	if l1 == 0 {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	q = l1 & 3
	r = 0
	if 4 <= uint32(l1) {
		goto i
	}
	v = r
j:
	g = l0 + v
	w = q
k:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if d == ab {
		goto l
	}
m:
	x = 1
	y = w - x
	if y != 0 {
		g = g + x
		w = y
		goto k
	}
	goto a
i:
	k = r
n:
	e = l0 + k
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if d == X {
		goto o
	}
p:
	s = e + 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if d == Y {
		goto q
	}
r:
	t = e + 2
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if d == Z {
		goto s
	}
t:
	u = e + 3
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if d == aa {
		goto u
	}
v:
	l = k + 4
	if l1&-4 != l {
		k = l
		goto n
	}
	if q == 0 {
		goto a
	}
	v = l
	goto j
o:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(c)
	goto p
q:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(c)
	goto r
s:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(c)
	goto t
u:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(c)
	goto v
l:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(c)
	goto m
d:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ah = ag - G
	*(*uint8)(unsafe.Add(a, uint32(b+G))) = uint8(ah)
	goto e
f:
	o = I
w:
	f = l0 + o
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b+J))))
	aj = ai + J
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aj)
	K = f + 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b+L))))
	al = ak + L
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(al)
	N = f + 2
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b+O))))
	an = am + O
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(an)
	P = f + 3
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	ap = ao + Q
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(ap)
	p = o + 4
	if l1&-4 != p {
		o = p
		goto w
	}
	if H == 0 {
		goto a
	}
	R = p
	goto g
}
func Fn8319(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, ae, b, af, F, ag, ah, g, G, ai, n, H, o, p, I, aj int32
	var J, ak, K, q, L, r, N, al, s, t, u, O, v, w, P, am int32
	var Q, an, R, x, S, y, T, ao, U, V, z, W, A, B, X, ap int32
	var Y, aq, Z, C, aa, D, ar, as, f, at, au, av, aw, h, ab, c int32
	var ax, i, d, ay, az, aA, E, j, ac, aB, aC, aD, k, aE, ad, aF int32
	var e int64
	_ = av
	l = 0
	ae = m.G0
	b = ae - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	if l2 != 0 {
		goto j
	}
	F = 9289563
k:
	ag = Fn9560(m, af, F, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == -1 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if g != 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, _consts[19]))
	f = as
b:
	if l2 == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if at != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9158226
d:
	au = *(*int32)(unsafe.Add(a, _consts[20]))
	av = Fn9569(m, l1, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = Fn9464(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	d = Fn12310(m, 23096848, c, i, i, i)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	if d == 0 {
		goto m
	}
	if d == 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aA != 0 {
		goto n
	}
	E = 1
	j = 0
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = 1048578
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = E
e:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = 0
	if ab != 0 {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(aD)+108)) = 1
	k = c
f:
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(h-8))) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(h-276))) = f
	ad = h - 280
	*(*int32)(unsafe.Add(a, uint32(ad))) = k
	aF = 0
	*(*uint16)(unsafe.Add(a, uint32(h-10))) = uint16(aF)
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ad
c:
	m.G0 = b + 32
	return
j:
	F = 8580230
	goto k
a:
	return
l:
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch G {
	case 0:
		goto p
	default:
		s = g
		t = G
	case 10:
		goto q
	}
r:
	if t == 5 {
		goto s
	}
	U = s
	V = t
t:
	if V == 8 {
		goto u
	}
v:
	Fn9533(m, 1, 8762438, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
q:
	n = 9205381
	H = g + 16
	if H == n {
		goto w
	}
	o = H
	p = n
	I = 10
x:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[21]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[21]))))
	if J == K {
		goto y
	}
	r = J - K
g:
	if r == 0 {
		f = n
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	al = *(*int32)(unsafe.Add(a, uint32(N)+12))
	s = N
	t = al
	goto r
p:
	ai = *(*int32)(unsafe.Add(a, _consts[19]))
	f = ai
	goto b
w:
	r = 0
	goto g
z:
	r = 0
	goto g
y:
	q = 1
	L = I - q
	if L != 0 {
		o = o + q
		p = p + q
		I = L
		goto x
	}
	goto z
s:
	u = 9164328
	O = s + 16
	if O == u {
		goto A
	}
	v = O
	w = u
	P = 5
B:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[21]))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[21]))))
	if Q == R {
		goto C
	}
	y = Q - R
h:
	if y == 0 {
		f = u
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = T
	V = ao
	goto t
A:
	y = 0
	goto h
D:
	y = 0
	goto h
C:
	x = 1
	S = P - x
	if S != 0 {
		v = v + x
		w = w + x
		P = S
		goto B
	}
	goto D
u:
	z = 9088657
	W = U + 16
	if W == z {
		goto E
	}
	A = W
	B = z
	X = 8
F:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[21]))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[21]))))
	if Y == Z {
		goto G
	}
	D = Y - Z
i:
	if D == 0 {
		f = z
		goto b
	}
	goto v
E:
	D = 0
	goto i
H:
	D = 0
	goto i
G:
	C = 1
	aa = X - C
	if aa != 0 {
		A = A + C
		B = B + C
		X = aa
		goto F
	}
	goto H
m:
	Fn9438(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	k = 0
	goto f
n:
	Fn12687(m, d, 1048578)
	a = m.M
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	aB = Fn9494(m, ab)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aB
	k = c
	goto f
}
func Fn9191(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, h, c, i, B, j, V, C, W, D, E, r, F, f, g, s int32
	var k, l, G, t, n, H, X, I, o, Y, u, Z, aa, v, ab, J int32
	var d, ac, ad, ae, K, p, L, af, w, N, x, e, ag, ah, ai, O int32
	var q, P, aj, y, Q, R, ak, al, z, am, S, A, an, ao, ap, b int32
	var T int64
	_ = ak
	U = m.G0
	h = U - 16
	m.G0 = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = -1
	switch l1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
		b = i
	case 3, 5:
		goto m
	case 4:
		goto n
	}
a:
	m.G0 = h + 16
	return b
n:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am != 0 {
		b = i
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S == -1 {
		b = i
		goto a
	}
	A = 0
	if l2 == A {
		b = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = S
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = T
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	ap = ao & 254
	*(*uint8)(unsafe.Add(a, uint32(l2)+24)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = an&2 | 1
	b = A
	goto a
l:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = aj
p:
	Q = -1
	if y == Q {
		b = Q
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R != 0 {
		goto q
	}
b:
	z = 0
	if l2 == z {
		b = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	b = z
	goto a
m:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = af
s:
	N = -1
	if w == N {
		b = N
		goto a
	}
	x = 0
	if l2 == x {
		b = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	b = x
	goto a
k:
	if l2 == 0 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B == 0 {
		goto u
	}
	J = B
v:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	b = 0
	goto a
t:
	b = 0
	goto a
u:
	j = h + 11
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+66)))
	C = (V - 97) & 255
	if uint32(C) <= 22 {
		goto w
	}
	D = 119
x:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(D)
	E = 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+67)))
	if r == 0 {
		u = E
		goto c
	}
	if r == 98 {
		f = E
		g = 0
		goto d
	}
	if r == 43 {
		goto y
	}
	F = 0
	f = F
	g = F
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if s == 0 {
		t = f
		n = g
		goto e
	}
	if s == 98 {
		goto z
	}
	if s != 43 {
		k = f
		l = g
		goto f
	}
	k = f
	l = 1
f:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if G == 98 {
		H = l
		goto g
	}
	if G != 43 {
		t = k
		n = l
		goto e
	}
	t = k
	n = 1
e:
	if t != 0 {
		H = n
		goto g
	}
	I = n
	o = 1
A:
	if I == 0 {
		u = o
		goto c
	}
	Y = 43
	*(*uint8)(unsafe.Add(a, uint32(o+j))) = uint8(Y)
	u = o + 1
c:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(u+j))) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = Fn27877(m, aa, h+11)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v == 0 {
		b = i
		goto a
	}
	J = v
	goto v
w:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[22]))))
	D = W
	goto x
y:
	f = 0
	g = 1
	goto d
g:
	X = 98
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(X)
	I = H
	o = 2
	goto A
z:
	k = 1
	l = g
	goto f
h:
	return 0
r:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if ac < 0 {
		goto B
	}
	ae = Fn27882(m, d)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if ae == 0 {
		p = K
		goto i
	}
	Fn27883(m, d)
	a = m.M
	p = K
i:
	if p < 0 {
		goto C
	}
	L = p
D:
	w = L
	goto s
B:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+56))
	p = ad
	goto i
C:
	*(*int32)(unsafe.Add(a, _consts[23])) = 8
	L = -1
	goto D
o:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if ag < 0 {
		goto E
	}
	ai = Fn27882(m, e)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if ai == 0 {
		q = O
		goto j
	}
	Fn27883(m, e)
	a = m.M
	q = O
j:
	if q < 0 {
		goto F
	}
	P = q
G:
	y = P
	goto p
E:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+56))
	q = ah
	goto j
F:
	*(*int32)(unsafe.Add(a, _consts[23])) = 8
	P = -1
	goto G
q:
	ak = Fn27888(m, R)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto h
	}
	goto b
	goto b
}
func Fn9368(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, i, d, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, c, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = h, k, q, t, w, z, C, F, I, L, P, S, V, Y, ab, af
	e = m.G0
	b = e - 48
	m.G0 = b
	switch int32(uint32(l2)>>4) - 1 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	}
b:
	m.G0 = b + 48
	return
l:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if ad&8 == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[24]))
	af = Fn27911(m, 9238264, 27, 1, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
k:
	aa = *(*int32)(unsafe.Add(a, _consts[24]))
	ab = Fn27911(m, 9053622, 12, 1, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch c&15 - 1 {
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
	default:
	}
c:
	if c&128 != 0 {
		goto s
	}
t:
	if c&256 != 0 {
		goto u
	}
d:
	if c&512 == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[24]))
	Y = Fn27911(m, 9235011, 12, 1, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
i:
	v = *(*int32)(unsafe.Add(a, _consts[24]))
	w = Fn27911(m, 9018148, 5, 1, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
h:
	s = *(*int32)(unsafe.Add(a, _consts[24]))
	t = Fn27911(m, 9044571, 5, 1, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
g:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if n&1 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int32)(unsafe.Add(a, _consts[24]))
	q = Fn27900(m, p, 9228693, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	j = *(*int32)(unsafe.Add(a, _consts[24]))
	k = Fn27900(m, j, 9228708, b+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = *(*int32)(unsafe.Add(a, _consts[24]))
	h = Fn27900(m, g, 8433154, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto b
	}
a:
	return
r:
	O = *(*int32)(unsafe.Add(a, _consts[24]))
	P = Fn27911(m, 9229770, 8, 1, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
q:
	K = *(*int32)(unsafe.Add(a, _consts[24]))
	L = Fn27911(m, 9238292, 12, 1, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
p:
	H = *(*int32)(unsafe.Add(a, _consts[24]))
	I = Fn27911(m, 9234728, 7, 1, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
o:
	E = *(*int32)(unsafe.Add(a, _consts[24]))
	F = Fn27911(m, 9243170, 9, 1, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
n:
	B = *(*int32)(unsafe.Add(a, _consts[24]))
	C = Fn27911(m, 9229466, 9, 1, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
m:
	y = *(*int32)(unsafe.Add(a, _consts[24]))
	z = Fn27911(m, 9236578, 7, 1, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
s:
	R = *(*int32)(unsafe.Add(a, _consts[24]))
	S = Fn27911(m, 9239845, 14, 1, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto t
u:
	U = *(*int32)(unsafe.Add(a, _consts[24]))
	V = Fn27911(m, 9229493, 9, 1, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn9678(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, l, h, d, n, i, o, p, j, c, r, q, f, s, e int32
	var g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) < 4 {
		goto b
	}
	if 1 < uint32(base.I32_popcnt(b)) {
		goto c
	}
	k = b<<2 + 12
	l = b << 3
	h = l + 16
	d = *(*int32)(unsafe.Add(a, _consts[25]))
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(h) <= uint32(n-i) {
		goto d
	}
	o = l + 32
	p = n - d
	if uint32(p) < uint32(o) {
		goto e
	}
	j = p
f:
	c = Fn9485(m, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[25])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j + c
	q = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = q + h
	f = q
h:
	if k != 0 {
		goto i
	}
j:
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	e = f
	g = s
a:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g + 1
	*(*int32)(unsafe.Add(a, uint32(e+g<<2)+12)) = l1
	return e
b:
	e = l0
	g = b
	goto a
c:
	e = l0
	g = b
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = i + h
	f = i
	goto h
e:
	j = o
	goto f
g:
	return 0
i:
	base.MemoryCopy(m, f, l0, k)
	goto j
}
func Fn10505(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, I, J, d, K, L, N, O, P, q, Q, R, b, S, g, T int32
	var U, V, W, k, X, c, f, Y, r, s, l, Z, aa, t, u, ab int32
	var ac, ad, ae, v, w, n, af, x, y, h, z, ag, A, B, C, D int32
	var E, o, ah, p, ai, aj, e, F, G, ak, i, al, j, am int32
	H = m.G0
	m.G0 = H - 32
	I = m.G0
	if I < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l0+K)))
	N = Fn9569(m, d, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(q)+20))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+64))
	b = m.T0[R].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if s == 2 {
		goto g
	}
	v = s
h:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x = n + af + 3
	if v&255 == 1 {
		C = n
		D = w
		E = x
		goto i
	}
	y = x
	h = n
	z = w
j:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(A) < uint32(h) {
		goto k
	}
	B = h
l:
	C = h
	D = z
	E = ag + y - B
i:
	o = E << 4
	ah = *(*int32)(unsafe.Add(a, _consts[26]))
	p = *(*int32)(unsafe.Add(a, _consts[27]))
	if uint32(ah-p) < uint32(o) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = p + o
	e = p
	F = 2097928
n:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ak + 1
	i = e
c:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	j = l1 + 28
b:
	am = m.G0
	m.G0 = am + 32
	return j
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = P
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g != 0 {
		goto o
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	if T == 60 {
		U = *(*int32)(unsafe.Add(a, uint32(l0)))
		j = U + 56
		goto b
	}
o:
	V = *(*int32)(unsafe.Add(a, _consts[16]))
	if V != 0 {
		goto p
	}
	k = g<<4 + 48
	X = *(*int32)(unsafe.Add(a, _consts[26]))
	c = *(*int32)(unsafe.Add(a, _consts[27]))
	if uint32(X-c) < uint32(k) {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = c + k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 23143648
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	i = c
	goto c
p:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = W
	goto b
q:
	f = Fn10053(m, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 262144
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 23143648
	i = f
	goto c
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if l&1 != 0 {
		goto r
	}
	t = l
s:
	if t != 0 {
		goto t
	}
	Fn10109(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	v = ae
	goto h
r:
	Z = *(*int32)(unsafe.Add(a, _consts[18]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+l)))
	t = aa
	goto s
t:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	y = u + ab + 3
	h = u
	z = ac
	goto j
k:
	B = A
	goto l
m:
	ai = Fn10053(m, o)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = ai
	F = 2360072
	goto n
}
func Fn10773(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, U, V, u, v, w, x, W, X, y, Y, Z, aa, z, b, A int32
	var B, l, C, D, ab, ac, ad, ae, c, af, ag, ah, ai, aj, ak, al int32
	var am, an, E, ao, n, ap, aq, F, ar, d, as, at, G, H, f, au int32
	var I, av, o, p, J, K, L, g, N, h, O, aw, q, i, j, ax int32
	var P, ay, az, Q, R, S, r, aA, s, aB, aC, e, T, aD, aE, aF int32
	var aG, k, aH int32
	t = 0
	U = m.G0
	m.G0 = U - 32
	V = m.G0
	if V < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = *(*int32)(unsafe.Add(a, uint32(u+v)))
	if w != 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	X = *(*int32)(unsafe.Add(a, uint32(x)+16))
	y = Fn10048(m, W, X, 512)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if y == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	z = Z
	b = y
	A = aa
k:
	B = *(*int32)(unsafe.Add(a, uint32(A+z+4)))
	if B != 0 {
		d = B
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	D = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if D != 0 {
		goto l
	}
	ad = Fn11576(m, b, C, l+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = ad
m:
	if c == 0 {
		goto n
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if aj&12 != 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	if al&2 != 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = am + an
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(E))) = b
e:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ao != 2 {
		d = c
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if n&1 != 0 {
		goto o
	}
	F = n
p:
	if F != 0 {
		d = c
		goto b
	}
	Fn10109(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = c
b:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if as&16 != 0 {
		q = b
		i = t
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if at != 8 {
		goto g
	}
	G = 776
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if b == f {
		goto q
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if au&1 != 0 {
		goto r
	}
	L = f
s:
	g = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = base.B2i32(g == b)
	if g == b {
		h = N
		goto c
	}
	if g != 0 {
		L = g
		goto s
	}
	h = N
c:
	O = h
t:
	if O == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = aw
	i = G
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+44))
	P = j + ax + 3
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ay != 1 {
		goto u
	}
	S = P
v:
	r = S << 4
	aA = *(*int32)(unsafe.Add(a, _consts[26]))
	s = *(*int32)(unsafe.Add(a, _consts[27]))
	if uint32(aA-s) < uint32(r) {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = s + r
	e = s
	T = i
x:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aD
	k = l1 + 28
d:
	aH = m.G0
	m.G0 = aH + 32
	return k
h:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10084(m, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = aG
	goto d
j:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = aE
	goto d
i:
	z = v
	b = w
	A = u
	goto k
a:
	return 0
l:
	ab = m.T0[D].(func(*base.Module, int32, int32) int32)(m, b, C)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	c = ab
	goto m
n:
	af = *(*int32)(unsafe.Add(a, _consts[16]))
	if af == 0 {
		goto y
	}
z:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = ai
	goto d
y:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn10083(m, b, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto z
o:
	ap = *(*int32)(unsafe.Add(a, _consts[18]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+n)))
	F = aq
	goto p
q:
	q = H
	i = G
	goto f
r:
	I = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if I == 0 {
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)+288))
	o = av
	p = I - 1
B:
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	K = base.B2i32(J == b)
	if J == b {
		h = K
		goto c
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto B
	}
	h = K
	goto c
A:
	O = 0
	goto t
u:
	az = *(*int32)(unsafe.Add(a, uint32(d)+60))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(Q) < uint32(j) {
		goto C
	}
	R = j
D:
	S = az + P - R
	goto v
C:
	R = Q
	goto D
w:
	aB = Fn10053(m, r)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	e = aB
	T = i | 262144
	goto x
}
func Fn11345(m *base.Module, l0 int32) {
	a := m.M
	var n, b, g, o, p, q, h, d, e, r, s, i, c, f, t, u int32
	var v, w, x, y, z, A, j, B, C, D, E, F, k, G, l, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U int32
	_, _, _, _, _ = p, v, z, L, P
	n = m.G0
	b = n - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	o = *(*int32)(unsafe.Add(a, _consts[28]))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, 9154747, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = l0 + 12
	d = g
d:
	e = Fn11481(m, b+32, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	switch e - 267 {
	case 0:
		goto f
	case 1, 2:
		goto g
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124:
		goto h
	case 79, 80, 81, 82, 83, 84, 85, 86, 87, 127, 128, 129:
		goto i
	case 125, 126:
		goto j
	case 130:
		goto k
	default:
	}
	if e == 0 {
		goto l
	}
	if e == 34 {
		c = h
		goto b
	}
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if s != 0 {
		goto m
	}
	i = 16
n:
	c = l0 + i
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != d {
		goto o
	}
	j = d
p:
	B = *(*int32)(unsafe.Add(a, _consts[29]))
	C = *(*int32)(unsafe.Add(a, _consts[30]))
	Fn11344(m, B, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if uint32(e-392) < 6 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if E != 6 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if F == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	l = G - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9438(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	d = j
	goto d
a:
	return
k:
	S = *(*int32)(unsafe.Add(a, _consts[29]))
	T = *(*int32)(unsafe.Add(a, _consts[30]))
	Fn11344(m, S, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto d
l:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J != d {
		goto q
	}
e:
	O = *(*int32)(unsafe.Add(a, _consts[28]))
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, 9139645, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn9978(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.G0 = b + 48
	return
j:
	c = l0 + 4
	goto b
f:
	c = l0
	goto b
g:
	c = h
	goto b
i:
	c = l0 + 8
	goto b
m:
	i = 8
	goto n
o:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t != d {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	y = *(*int32)(unsafe.Add(a, _consts[28]))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, 9154722, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
t:
	j = f
	goto p
r:
	u = *(*int32)(unsafe.Add(a, _consts[28]))
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, 9139066, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == x {
		goto t
	}
	goto s
q:
	K = *(*int32)(unsafe.Add(a, _consts[28]))
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, 9139066, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn11371(m *base.Module, l0 int32) {
	a := m.M
	var c, b, D, n, E, g, o, F, d, G, H, I, p, J, q, K int32
	var L, r, s, t, N, e, u, O, P, Q, v, w, x, R, h, y int32
	var S, i, T, j, k, U, l, V, z, A, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, f, af, ag, B, ah, C, ai, aj int32
	_ = ab
	c = m.G0
	b = c + -64
	m.G0 = b
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if D&2 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if n != 0 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if t != 0 {
		goto h
	}
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if x == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	h = R
	y = x * 24
j:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if S == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i)+7)))
	if T&16 != 0 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		goto l
	}
m:
	l = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if l == 0 {
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l)+7)))
	if V&16 != 0 {
		f = l
		goto d
	}
b:
	z = 24
	A = y - z
	if A != 0 {
		h = h + z
		y = A
		goto j
	}
c:
	m.G0 = b - -64
	return
d:
	af = *(*int32)(unsafe.Add(a, uint32(f)+108))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+104))
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if B != 0 {
		goto n
	}
	C = 9355702
o:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	Fn11864(m, ag, af, 8501030, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ab = Fn9852(m, aa, c+-4, c+-8, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	Fn11865(m, 64, 8499766, c+-48)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	Fn11865(m, 64, 8500490, c+-32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = E
	o = n * 24
q:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if F == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if G&16 == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+108))
	I = *(*int32)(unsafe.Add(a, uint32(d)+104))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p != 0 {
		goto r
	}
	q = 9355702
s:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	Fn11864(m, I, H, 8501030, c+-16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	goto g
e:
	r = 24
	s = o - r
	if s != 0 {
		g = g + r
		o = s
		goto q
	}
	goto t
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = J + 16
	goto s
a:
	return
h:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	e = N
	u = t * 24
u:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if O != 0 {
		goto v
	}
w:
	v = 24
	w = u - v
	if w != 0 {
		e = e + v
		u = w
		goto u
	}
	goto i
v:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+15)))
	if Q&16 != 0 {
		goto p
	}
	goto w
l:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k)+7)))
	if U&16 != 0 {
		f = k
		goto d
	}
	goto m
n:
	ah = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = ah + 16
	goto o
}
func Fn11475(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, x, y, z, A, j, h, B, k, C, D, l, E, n, F int32
	var G, H, I, J, o, p, d, q, K, r, f, L, i, N, g, O int32
	var c, P, Q, R, S, s, T, e, U, V, t, W, u, v, X, Y int32
	var Z, aa, ab int32
	w = m.G0
	b = w - 16
	m.G0 = b
	x = Fn11757(m, l0, b+12, b+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn11514(m, 25635636, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(A)
	j = -1
	if x != j {
		goto e
	}
	v = j
f:
	m.G0 = b + 16
	return v
a:
	return 0
g:
	Fn11865(m, 64, 8926855, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	X = *(*int32)(unsafe.Add(a, _consts[31]))
	Y = Fn11526(m, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	Fn11865(m, 64, 8762352, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[32])) = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == -1 {
		goto g
	}
	B = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if B == 1 {
		goto i
	}
	n = h
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = F
	q = n
k:
	*(*int32)(unsafe.Add(a, _consts[35])) = d
	*(*int32)(unsafe.Add(a, _consts[32])) = d
	*(*int32)(unsafe.Add(a, _consts[36])) = d + q
	if d == 0 {
		goto l
	}
m:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if K != 0 {
		goto n
	}
	r = 8
o:
	*(*int32)(unsafe.Add(a, _consts[38])) = r
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f != 0 {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if N&64 != 0 {
		c = i
		goto b
	}
	g = i
q:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
	c = g
b:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if P&64 == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, _consts[39])) = c
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if R&64 != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	s = S - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, _consts[40])) = 0
	e = *(*int32)(unsafe.Add(a, _consts[41]))
	if e != 0 {
		goto t
	}
u:
	u = 0
	*(*uint8)(unsafe.Add(a, _consts[42])) = uint8(u)
	*(*int32)(unsafe.Add(a, _consts[43])) = 1
	v = u
	goto f
v:
	G = *(*int32)(unsafe.Add(a, _consts[44]))
	H = *(*int32)(unsafe.Add(a, _consts[45]))
	I = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, 25640796, 25640800, G, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	p = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	d = o
	q = p
	goto k
i:
	k = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = k
	*(*int32)(unsafe.Add(a, _consts[45])) = h
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[44])) = C
	Fn11470(m, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[48]))
	if l != 0 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = E
	goto j
l:
	*(*int32)(unsafe.Add(a, _consts[32])) = 0
	goto m
n:
	r = 7
	goto o
p:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if L&64 == 0 {
		g = f
		goto q
	}
	c = f
	goto b
r:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
	goto s
t:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if U&64 != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	t = V - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto d
	}
	Fn9438(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[41])) = 0
	goto u
}
func Fn11476(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, l, b, n, o, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, h, E, F, i, G, H, I, J, c, K, L, N int32
	var O, P, f, Q, R, S, g, j, T, U, V, e, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, k, ag, ah, ai, aj, ak int64
	_, _, _, _, _, _, _ = n, o, p, r, s, u, H
	d = 0
	l = m.G0
	b = l - 144
	m.G0 = b
	X = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	n = 25640724
	aa = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = aa
	ab = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = ab
	*(*int32)(unsafe.Add(a, _consts[52])) = d
	*(*int64)(unsafe.Add(a, _consts[53])) = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = 4
	ac = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	o = 25640760
	ad = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int32)(unsafe.Add(a, _consts[56])) = 0
	*(*int64)(unsafe.Add(a, _consts[57])) = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = 8
	p = 25640756
	q = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	r = 25640748
	ae = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ae
	s = 25640740
	af = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = af
	t = 0
	*(*uint8)(unsafe.Add(a, _consts[58])) = uint8(t)
	k = 0
	*(*int64)(unsafe.Add(a, _consts[59])) = k
	*(*int64)(unsafe.Add(a, _consts[60])) = k
	u = 25635604
	ag = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = 0
	v = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	ah = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	ai = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	aj = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	y = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = base.I64_rotl(ag, int64(32))
	z = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = z
	A = Fn11475(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if i == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, _consts[62])) = 0
	H = 25635629
	I = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	J = 1
	*(*uint8)(unsafe.Add(a, _consts[64])) = uint8(J)
	c = Fn9477(m, 32768)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 16
	L = Fn11463(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto f
	}
	f = d
g:
	Q = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn9684(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[25]))
	g = S
h:
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Fn9438(m, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if j != 0 {
		g = j
		goto h
	}
	*(*uint8)(unsafe.Add(a, _consts[64])) = uint8(I)
	if i != 0 {
		e = f
		goto b
	}
	Fn11867(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn11868(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = f
b:
	Fn11468(m, b+8)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		m.G0 = b + 144
		return e
	}
a:
	return 0
c:
	C = *(*int32)(unsafe.Add(a, _consts[16]))
	if C != 0 {
		e = d
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = D + 16
	if l1 == 8 {
		goto i
	}
	Fn11856(m, 1, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = d
	goto b
i:
	Fn11856(m, 2, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = d
	goto b
d:
	*(*int32)(unsafe.Add(a, _consts[65])) = 0
	G = 1
	*(*uint8)(unsafe.Add(a, _consts[63])) = uint8(G)
	goto e
f:
	O = Fn11477(m, 2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = O
	goto g
}
func Fn11768(m *base.Module, l0 int32) int32 {
	a := m.M
	var aA, j, k, K, L, p, N, b, O, P, Q, aB, aC, aD, aE, aF int32
	var aG, aH, aI, e, R, S, T, q, c, U, d, aJ, r, V, aK, s int32
	var W, aL, t, X, aM, u, Y, aN, v, Z, aO, aa, ab, aP, ac, ad int32
	var g, ae, aQ, af, ag, w, aR, l, x, aS, y, z, A, ah, ai, aj int32
	var B, ak, C, al, am, aT, an, ao, D, aU, n, E, aV, F, G, H int32
	var ap, aq, ar, I, as, J, at, au, aW, av, aX, aY, aw, aZ, o, h int32
	var a0, ax, ay, a1, i, az, a2, a3, f int32
	_ = a2
	aA = m.G0
	j = aA - 16
	m.G0 = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k&64 != 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if K == 0 {
		goto n
	}
	g = K
o:
	ae = *(*int32)(unsafe.Add(a, _consts[66]))
	aQ = *(*int32)(unsafe.Add(a, _consts[67]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+(aQ|g)<<2)))
	if af != -1 {
		goto p
	}
q:
	am = *(*int32)(unsafe.Add(a, _consts[68]))
	aT = *(*int32)(unsafe.Add(a, _consts[69]))
	an = *(*int32)(unsafe.Add(a, uint32(am+(aT|g)<<2)))
	if an != -1 {
		goto r
	}
s:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 2 <= uint32(au) {
		goto t
	}
	i = l0
	az = k
u:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = az | 64
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	a2 = Fn11284(m, 25635812, i, j)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	f = i
a:
	m.G0 = j + 16
	return f
m:
	f = l0
	goto a
n:
	L = l0 + 16
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = 5381
	if 8 <= uint32(p) {
		goto v
	}
	c = L
	U = p
	d = N
w:
	switch U - 1 {
	case 0:
		aa = c
		ab = d
		goto c
	case 1:
		v = c
		Z = d
		goto d
	case 2:
		u = c
		Y = d
		goto e
	case 3:
		t = c
		X = d
		goto f
	case 4:
		s = c
		W = d
		goto g
	case 5:
		r = c
		V = d
		goto h
	case 6:
		goto x
	default:
		ac = d
	}
y:
	ad = ac | -2147483648
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad
	g = ad
	goto o
v:
	b = L
	O = p
	P = N
z:
	Q = 7
	aB = int32(*(*int8)(unsafe.Add(a, uint32(b+Q))))
	aC = int32(*(*int8)(unsafe.Add(a, uint32(b+6))))
	aD = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	aE = int32(*(*int8)(unsafe.Add(a, uint32(b+4))))
	aF = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	aG = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	aH = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	aI = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	e = 33
	R = aB + (aC+(aD+(aE+(aF+(aG+(aH+(aI+P*e)*e)*e)*e)*e)*e)*e)*e
	S = 8
	T = b + S
	q = O - S
	if uint32(Q) < uint32(q) {
		b = T
		O = q
		P = R
		goto z
	}
	c = T
	U = q
	d = R
	goto w
c:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	ac = aP + ab*33
	goto y
d:
	aO = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	aa = v + 1
	ab = aO + Z*33
	goto c
e:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	v = u + 1
	Z = aN + Y*33
	goto d
f:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	u = t + 1
	Y = aM + X*33
	goto e
g:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	t = s + 1
	X = aL + W*33
	goto f
h:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	s = r + 1
	W = aK + V*33
	goto g
x:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	r = c + 1
	V = aJ + d*33
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = au - 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = Fn9485(m, o&-8+24)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	ax = h + 16
	if o != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	ay = k&512 | 22
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ay
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(o+ax))) = uint8(a1)
	i = h
	az = ay
	goto u
C:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = aY - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aw
	if aw != 0 {
		f = n
		goto a
	}
	if k&128 != 0 {
		goto D
	}
	Fn9438(m, l0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	f = n
	goto a
E:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = aW - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = av
	if av != 0 {
		f = l
		goto a
	}
	if k&128 != 0 {
		goto F
	}
	Fn9438(m, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	f = l
	goto a
p:
	ag = af
G:
	w = ag + ae
	aR = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if aR != g {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(w)+20))
	x = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x != aS {
		goto i
	}
	y = 0
	if x == y {
		C = y
		goto j
	}
	z = l + 16
	A = l0 + 16
	ah = x
H:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ai == aj {
		goto I
	}
	C = ai - aj
j:
	if C == 0 {
		goto E
	}
i:
	al = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if al != -1 {
		ag = al
		goto G
	}
	goto q
I:
	B = 1
	ak = ah - B
	if ak != 0 {
		z = z + B
		A = A + B
		ah = ak
		goto H
	}
	C = y
	goto j
r:
	ao = an
J:
	D = ao + am
	aU = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if aU != g {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(D)+20))
	E = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if E != aV {
		goto k
	}
	F = 0
	if E == F {
		J = F
		goto l
	}
	G = n + 16
	H = l0 + 16
	ap = E
K:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aq == ar {
		goto L
	}
	J = aq - ar
l:
	if J == 0 {
		goto C
	}
k:
	at = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if at != -1 {
		ao = at
		goto J
	}
	goto s
L:
	I = 1
	as = ap - I
	if as != 0 {
		G = G + I
		H = H + I
		ap = as
		goto K
	}
	J = F
	goto l
F:
	Fn27978(m, l0)
	a = m.M
	f = l
	goto a
b:
	return 0
D:
	Fn27978(m, l0)
	a = m.M
	f = n
	goto a
A:
	base.MemoryCopy(m, ax, l0+16, o)
	goto B
}
func Fn12245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aD, j, k, Y, l, aE, o, Z, aa, ab, x, aF, aG, ac, aH, aI int32
	var aJ, ad, ae, c, aK, b, y, af, ag, z, ah, A, ai, aj, B, ak int32
	var C, al, D, E, am, F, an, ao, d, e, g, n, aL, G, p, q int32
	var H, ap, I, aq, ar, J, r, s, K, as, at, au, L, t, N, av int32
	var O, aw, ax, P, f, h, aM, ay, az, u, aN, Q, R, aO, S, aP int32
	var aQ, aA, aR, aS, aT, T, aU, U, aB, v, aV, aW, V, aX, aY, aZ int32
	var a0, a1, W, X, aC, w, a2, i int32
	aD = m.G0
	j = aD - 32
	m.G0 = j
	k = -1
	if l0 == 0 {
		i = k
		goto b
	}
	if l1 == 0 {
		i = k
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l <= Y {
		goto h
	}
	ad = Y
i:
	ae = 0
	if ad != 0 {
		U = ae
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == 0 {
		U = ae
		goto e
	}
	aK = m.G0
	b = aK - 1024
	m.G0 = b
	if c != 0 {
		goto j
	}
	T = 0
k:
	m.G0 = b + 1024
	if T != 0 {
		U = T
		goto e
	}
	Fn12324(m, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	i = k
b:
	m.G0 = j + 32
	return i
l:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 8935055
	w = 0
	Fn12326(m, l0, 1, 114, 3, w, w, w, w, 8580213, j+16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	i = k
	goto b
h:
	if l <= 0 {
		goto m
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if aE&8 != 0 {
		goto n
	}
	o = 20
o:
	if uint32(o) <= uint32(l) {
		goto l
	}
	Z = 1
	aa = int32(uint32(l+Z) >> (uint(Z) % 32))
	if uint32(o-aa) < uint32(l) {
		goto p
	}
	ab = aa + l
q:
	x = ab
r:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aG = *(*int32)(unsafe.Add(a, _consts[70]))
	ac = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, aF, x<<2)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if ac == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ac
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ad = aJ
	goto i
m:
	x = 5
	goto r
n:
	o = 40
	goto o
p:
	ab = o
	goto q
a:
	return 0
s:
	Fn12324(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	i = k
	goto b
e:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if aB == 2147483647 {
		goto t
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(aW+V<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if V == 0 {
		goto u
	}
	W = aB
	X = V
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = W
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = W + aC
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = X + aC
	i = X
	goto b
j:
	y = 1023
	if (b^c)&3 != 0 {
		goto w
	}
	if c&3 == 0 {
		goto x
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(af)
	if af == 0 {
		goto y
	}
	ag = 1
	z = b + ag
	ah = 1022
	A = c + ag
	if A&3 == 0 {
		goto z
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ai)
	if ai == 0 {
		f = ah
		h = z
		goto c
	}
	aj = 2
	B = b + aj
	ak = 1021
	C = c + aj
	if C&3 == 0 {
		goto A
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(al)
	if al == 0 {
		f = ak
		h = B
		goto c
	}
	D = 3
	E = b + D
	am = 1020
	F = c + D
	if F&D == 0 {
		goto B
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(an)
	if an == 0 {
		f = am
		h = E
		goto c
	}
	ao = 4
	d = 1019
	e = b + ao
	g = c + ao
	n = 1
d:
	if n == 0 {
		P = e
		goto f
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aL == 0 {
		goto C
	}
	if uint32(d) < 4 {
		r = d
		s = e
		K = g
		goto g
	}
	G = d
	p = e
	q = g
D:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	ap = -2139062144
	if (16843008-H|H)&ap != ap {
		as = G
		at = p
		au = q
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = H
	I = 4
	aq = p + I
	ar = q + I
	J = G - I
	if 3 < uint32(J) {
		G = J
		p = aq
		q = ar
		goto D
	}
	r = J
	s = aq
	K = ar
g:
	if r == 0 {
		P = s
		goto f
	}
	as = r
	at = s
	au = K
E:
	L = as
	t = at
	N = au
F:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(av)
	if av == 0 {
		goto G
	}
	O = 1
	aw = t + O
	ax = L - O
	if ax != 0 {
		L = ax
		t = aw
		N = N + O
		goto F
	}
	P = aw
f:
	f = 0
	h = P
c:
	if f != 0 {
		goto H
	}
I:
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+1023)) = uint8(aM)
	ay = Fn27955(m, b)
	a = m.M
	az = b + ay
	if ay != 0 {
		goto J
	}
	R = az
K:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aO != 47 {
		aA = 9225378
		goto L
	}
	S = R
M:
	if S == b {
		goto N
	}
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aQ)
O:
	aA = b
L:
	aR = *(*int32)(unsafe.Add(a, _consts[71]))
	aS = m.T0[aR].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	T = aS
	goto k
w:
	r = y
	s = b
	K = c
	goto g
x:
	d = y
	e = b
	g = c
	n = 1
	goto d
y:
	f = y
	h = b
	goto c
z:
	d = ah
	e = z
	g = A
	n = 1
	goto d
A:
	d = ak
	e = B
	g = C
	n = 1
	goto d
B:
	d = am
	e = E
	g = F
	n = 1
	goto d
C:
	f = d
	h = e
	goto c
G:
	f = L
	h = t
	goto c
H:
	base.MemoryFill(m, h, int32(0), f)
	goto I
J:
	u = az
P:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aN == 47 {
		S = u
		goto M
	}
	Q = u - 1
	if uint32(b) < uint32(Q) {
		u = Q
		goto P
	}
	R = Q
	goto K
N:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aP)
	goto O
t:
	*(*int32)(unsafe.Add(a, uint32(j))) = 9302426
	v = 0
	Fn12326(m, l0, 1, 114, 3, v, v, v, v, 8580213, j)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	i = k
	goto b
u:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[aY].(func(*base.Module, int32))(m, aX)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = U
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	W = a1
	X = a0
	goto v
}
func Fn12276(m *base.Module, l0 int32) {
	a := m.M
	var Z, g, aa, b, t, u, ab, e, l, ac, ad, h, ae, n, v, w int32
	var x, y, af, ag, ah, z, A, o, B, ai, aj, C, p, D, E, ak int32
	var F, G, H, al, i, I, J, K, am, L, N, an, O, ao, ap, c int32
	var j, aq, ar, P, q, Q, R, S, r, T, f, U, as, V, at, au int32
	var W, s, X, Y, k, av, aw, d, ax, ay, az, aA, aB int32
	_ = aA
	Z = m.G0
	g = Z - 16
	m.G0 = g
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b = *(*int32)(unsafe.Add(a, uint32(aa)+64))
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t & -9
	if t&2 == 0 {
		goto c
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i <= 0 {
		goto g
	}
	I = 1
	J = i - I
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if i != I {
		goto h
	}
	L = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = L
	N = K + J<<2
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = an
j:
	Fn12343(m, O)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	j = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if j != 0 {
		goto k
	}
l:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if j != 0 {
		goto m
	}
	q = l0 + 468
n:
	Q = -1
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	S = R + ap
	if uint32(S) < uint32(R) {
		goto o
	}
	r = S
p:
	T = r + 20
	if uint32(T) < uint32(r) {
		goto q
	}
	f = T
r:
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	U = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	if U == 0 {
		d = c
		goto b
	}
	if uint32(f) < 1000001 {
		d = c
		goto b
	}
	if f != -1 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(g))) = 9340168
	k = 0
	Fn12326(m, l0, 1, 114, 3, k, k, k, k, 8580213, g)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = aw
b:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if ax&64 != 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 249 < ay-az {
		goto d
	}
	aA = Fn12331(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
d:
	m.G0 = g + 16
	return
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ab = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ab
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = ac - ad
	if uint32(h) < 81 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)+16))
	n = Fn12136(m, ae, h-80)
	a = m.M
	if n != 0 {
		goto u
	}
	y = h
v:
	af = *(*int32)(unsafe.Add(a, uint32(l)+16))
	Fn12148(m, af, e, y)
	a = m.M
e:
	ag = Fn12331(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if 0 < ag {
		goto c
	}
	z = -1
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	B = *(*int32)(unsafe.Add(a, uint32(o)+36))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	C = B + (ai - aj)
	if uint32(C) < uint32(B) {
		goto w
	}
	p = C
x:
	D = A + p
	if uint32(D) < uint32(A) {
		goto y
	}
	E = D
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	ak = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ak == 5 {
		goto A
	}
B:
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al | 2
	goto f
u:
	v = *(*int32)(unsafe.Add(a, uint32(e)+36))
	w = v + n
	if uint32(w) < uint32(v) {
		goto C
	}
	x = w
D:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = x
	y = h - n
	goto v
C:
	x = -1
	goto D
a:
	return
w:
	p = z
	goto x
y:
	E = z
	goto z
A:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	G = F + p
	if uint32(G) < uint32(F) {
		goto E
	}
	H = G
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+444)) = H
	goto B
E:
	H = -1
	goto F
g:
	O = 0
	goto j
h:
	am = *(*int32)(unsafe.Add(a, uint32(K+i<<2-8)))
	L = am
	goto i
k:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+72)))
	if aq&2 != 0 {
		d = c
		goto b
	}
	goto l
m:
	q = j + 76
	goto n
o:
	r = Q
	goto p
q:
	f = Q
	goto r
s:
	as = base.I32_div_u_s(f, U)
	V = -1
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = P + (at - au)
	if uint32(W) < uint32(P) {
		goto G
	}
	s = W
H:
	X = s + ar
	if uint32(X) < uint32(s) {
		goto I
	}
	Y = X
J:
	if uint32(as) <= uint32(Y) {
		d = c
		goto b
	}
	goto t
G:
	s = V
	goto H
I:
	Y = V
	goto J
}
func Fn12651(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, B, g, C, o, D, h, p, i, f, e, q, r, s, t, u int32
	var j, E, k, F, G, H, I, c, l, v, b, J, K, L, N, O int32
	var d, w, x, y, z, P, A, Q, R int32
	_ = D
	n = 0
	if l0 == n {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, _consts[72]))
	g = m.T0[B].(func(*base.Module, int32) int32)(m, 1000)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if g != 0 {
		goto e
	}
	A = n
f:
	return A
d:
	return 0
g:
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[Q].(func(*base.Module, int32))(m, f)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		return 0
	}
b:
	return 0
e:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if o == 0 {
		goto h
	}
	D = base.B2i32(uint32(l1-1) < 2)
	h = l0
	p = o
	i = g
	f = g
	e = 1000
i:
	q = i - f
	if q <= e-10 {
		goto j
	}
	if 0 < e {
		goto k
	}
	j = 1
l:
	E = *(*int32)(unsafe.Add(a, _consts[70]))
	k = m.T0[E].(func(*base.Module, int32, int32) int32)(m, f, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if k == 0 {
		goto m
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	c = I
	l = k
	v = j
	b = k + q
n:
	if uint32(l1-1) < 2 {
		goto c
	}
	if c&255 != 60 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 997485606
	d = b + 4
a:
	w = h + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if x != 0 {
		h = w
		p = x
		i = d
		f = l
		e = v
		goto i
	}
	y = d
	z = l
o:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(P)
	A = z
	goto f
h:
	y = g
	z = g
	goto o
j:
	c = p
	l = f
	v = e
	b = i
	goto n
k:
	if 999999999 < uint32(e) {
		goto g
	}
	r = 1000000000
	s = 1
	t = int32(uint32(e+s) >> (uint(s) % 32))
	if uint32(r-t) < uint32(e) {
		goto p
	}
	u = t + e
q:
	j = u
	goto l
p:
	u = r
	goto q
m:
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[G].(func(*base.Module, int32))(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	return 0
c:
	if l1 != 3 {
		goto r
	}
	if c&255 == 62 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 997484326
		d = b + 4
		goto a
	}
r:
	if uint32(l1-1) < 2 {
		goto s
	}
	if c&255 == 38 {
		J = 59
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(J)
		*(*int32)(unsafe.Add(a, uint32(b))) = 1886216486
		d = b + 5
		goto a
	}
s:
	if l1 != 0 {
		goto t
	}
	if c&255 == 34 {
		K = 15220
		*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(K)
		*(*int32)(unsafe.Add(a, uint32(b))) = 1869967654
		d = b + 6
		goto a
	}
t:
	if l1 != 0 {
		goto u
	}
	if c&255 == 9 {
		L = 59
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(L)
		*(*int32)(unsafe.Add(a, uint32(b))) = 964174630
		d = b + 5
		goto a
	}
u:
	if l1 != 0 {
		goto v
	}
	if c&255 == 10 {
		N = 59
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(N)
		*(*int32)(unsafe.Add(a, uint32(b))) = 1098392358
		d = b + 5
		goto a
	}
v:
	if c&255 != 13 {
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(c)
		d = b + 1
		goto a
	}
	O = 59
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(b))) = 1148724006
	d = b + 5
	goto a
}
func Fn12671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var j, w, b, r, x, d, s, y, z, k, A, c, l, e, B, f int32
	var C, D, n, E, F, G, t, H, p, I, h, J, K, L, N, O int32
	var P, Q, R, g, S, T, o, U, i, V, W, X, Y, Z, aa, u int32
	var v, ab, ac, q int32
	j = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	if l3 == j {
		goto h
	}
	r = Fn12484(m, l0, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if r != 0 {
		c = r
		l = j
		goto b
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	s = 1
	y = Fn12213(m, d, d, d, d, l0, 20, 1650, 2, d, l2, l3, d, d, 9345200, b - -64)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if 0 <= y {
		c = d
		l = s
		goto b
	}
	k = 0
	Fn12202(m, k, k, k, 20, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = d
	l = s
b:
	e = Fn12484(m, l0, l4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if e == 0 {
		goto i
	}
	if l == 0 {
		goto j
	}
d:
	if c != 0 {
		goto k
	}
l:
	t = 0
	if e != 0 {
		u = e
		v = t
		goto e
	}
	q = t
f:
	m.G0 = b + 80
	return q
h:
	c = j
	l = j
	goto b
a:
	return 0
e:
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[ab].(func(*base.Module, int32))(m, u)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	q = v
	goto f
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = Fn12472(m, H, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = Fn12514(m, e, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if h != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	g = 0
	S = Fn12213(m, g, g, g, g, l0, 20, 1651, 2, g, l2, l4, e, g, 9312918, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if 0 <= S {
		i = g
		goto c
	}
	o = 0
	Fn12202(m, o, o, o, 20, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = g
c:
	if c != 0 {
		goto n
	}
o:
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[X].(func(*base.Module, int32))(m, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if p != 0 {
		goto p
	}
g:
	if h == 0 {
		q = i
		goto f
	}
	u = h
	v = i
	goto e
i:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	C = Fn12213(m, f, f, f, f, l0, 20, 1650, 2, f, l2, l4, f, f, 9345200, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 0 <= C {
		goto d
	}
	n = 0
	Fn12202(m, n, n, n, 20, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
k:
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[F].(func(*base.Module, int32))(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto l
m:
	K = *(*int32)(unsafe.Add(a, _consts[73]))
	if 2 <= K {
		goto q
	}
r:
	Q = Fn12660(m, l1, c, e, h, l5, l6)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	i = Q
	goto c
q:
	if c != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	Fn12658(m, 9345640, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	Fn12658(m, 9345688, b+48)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn12660(m, l1, c, e, h, l5, l6)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = N
	goto c
n:
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[V].(func(*base.Module, int32))(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto o
p:
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[Z].(func(*base.Module, int32))(m, p)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn12712(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, k, l, n, o, p, q, r, e, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, f, c, T, U, V, W, X, Y, g, Z, aa, ab, ac int32
	var h, d, ad, ae, af, ag, ah, ai, i, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, j, ay, az, aA, aB, aC int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = k, o, q, s, u, x, A, C, E, G, I, K, N, P, R, U
	_, _, _, _, _, _, _, _, _, _, _, _ = X, Z, ab, ae, ah, aj, am, ao, aq, at, az, aB
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = Fn12586(m, b, 10, 9293689)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	o = Fn12618(m, b, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn12586(m, b, 1, 9298503)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if e != 0 {
		goto f
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = Fn12618(m, b, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	switch z - 1 {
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
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	case 8:
		goto p
	case 9:
		goto q
	default:
	}
b:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	switch al - 2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
c:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if as != 0 {
		goto u
	}
v:
	aB = Fn12586(m, b, 2, 9336385)
	a = m.M
	aC = m.ExcPending
	if aC == 0 {
		return
	}
a:
	return
f:
	s = Fn12618(m, b, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn12586(m, b, 1, 9158226)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
q:
	ab = Fn12586(m, b, 11, 9258752)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if h == 0 {
		goto d
	}
	d = h
w:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = Fn12618(m, b, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag == 0 {
		goto d
	}
	ah = Fn12586(m, b, 3, 9290083)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != 0 {
		d = i
		goto w
	}
d:
	aj = Fn12586(m, b, 1, 9258561)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
p:
	R = Fn12586(m, b, 2, 9258761)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if f == 0 {
		goto e
	}
	c = f
x:
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = Fn12618(m, b, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W == 0 {
		goto e
	}
	X = Fn12586(m, b, 3, 9290083)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g != 0 {
		c = g
		goto x
	}
e:
	Z = Fn12586(m, b, 1, 9258561)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
o:
	P = Fn12586(m, b, 9, 9042176)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
n:
	N = Fn12586(m, b, 8, 9074040)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
m:
	K = Fn12586(m, b, 9, 9049985)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
l:
	I = Fn12586(m, b, 7, 9007199)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
k:
	G = Fn12586(m, b, 7, 9045315)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
j:
	E = Fn12586(m, b, 6, 9100062)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
i:
	C = Fn12586(m, b, 3, 9121309)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
h:
	A = Fn12586(m, b, 6, 9132566)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
t:
	aq = Fn12586(m, b, 7, 9121491)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
s:
	ao = Fn12586(m, b, 9, 9123930)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
r:
	am = Fn12586(m, b, 10, 9123106)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
u:
	at = Fn12586(m, b, 2, 9286290)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ax != 0 {
		goto y
	}
	j = 3
z:
	Fn12585(m, av, aw, -1, j)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn12586(m, b, 1, 9286291)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto v
y:
	j = 1
	goto z
}
func Fn13228(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, f, b, X, n, Y, x, Z, y, aa, ab, z, ac, ad, g, A int32
	var B, C, D, o, E, ae, F, G, h, H, c, i, I, af, ag, ah int32
	var d, J, K, L, ai, N, O, e, P, aj, j, k, ak, al, am, an int32
	var ao, Q, R, S, T, p, q, r, s, t, u, ap, U, V, v, W int32
	var w, aq, ar, as, at, au, av, aw int32
	l = 0
	f = m.G0
	b = f + -64
	m.G0 = b
	if l0 == l {
		goto b
	}
	if l1 != 2 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n <= 1 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	if Z == 4 {
		goto l
	}
	Fn13222(m, l0, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	if ac == 4 {
		goto m
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8813760
	Fn13163(m, l0, 11, 9313814, f+-48)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
j:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8503715
	Fn13163(m, l0, 12, 9313814, f+-16)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto b
	}
a:
	return
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8591548
	Fn13163(m, l0, 23, 9313814, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
n:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Q == 0 {
		goto o
	}
	R = Fn27955(m, Q)
	a = m.M
	S = 0
	if S < R {
		goto p
	}
	T = S
q:
	p = T
r:
	q = *(*int32)(unsafe.Add(a, uint32(e)+24))
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if q == r {
		goto d
	}
	if p <= 0 {
		goto d
	}
	if q == 0 {
		goto s
	}
	if r == 0 {
		goto t
	}
	s = q
	t = r
	u = p - 1
u:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	V = ap - U
	if V != 0 {
		W = V
		goto v
	}
	if u == 0 {
		goto d
	}
	v = 1
	if U != 0 {
		s = s + v
		t = t + v
		u = u - v
		goto u
	}
d:
	W = 0
v:
	w = W
f:
	aq = Fn13227(m, l0, base.B2i32(w == 0))
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn13167(m, l0, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, at, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, av, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
c:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, ak, j)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, am, k)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8813760
	Fn13163(m, l0, 11, 9313814, f+-32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = F
	H = G + h<<2
	c = *(*int32)(unsafe.Add(a, uint32(H)))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = i
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I == i {
		d = h
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if af == 4 {
		d = h
		goto h
	}
	Fn13222(m, l0, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = ah
h:
	if d <= 0 {
		j = i
		k = c
		goto c
	}
	J = 1
	K = d - J
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != J {
		goto w
	}
	N = 0
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = N
	O = L + K<<2
	e = *(*int32)(unsafe.Add(a, uint32(O)))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if e == P {
		j = i
		k = c
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if aj == 4 {
		goto n
	}
	j = e
	k = c
	goto c
i:
	ae = *(*int32)(unsafe.Add(a, uint32(o+D<<2-8)))
	F = ae
	G = o
	h = E
	goto g
m:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g <= 0 {
		goto y
	}
	A = 1
	B = g - A
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == A {
		F = l
		G = C
		h = 0
		goto g
	}
	D = g
	o = C
	E = B
	goto i
l:
	y = n - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D = n
	o = aa
	E = y
	goto i
y:
	j = 0
	k = l
	goto c
w:
	ai = *(*int32)(unsafe.Add(a, uint32(L+d<<2-8)))
	N = ai
	goto x
o:
	p = 0
	goto r
p:
	T = R
	goto q
s:
	w = -1
	goto f
t:
	w = 1
	goto f
}
func Fn13955(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, B, C, D, h, E, F, G, H, I, i, J, j, k, l int32
	var c, K, L, N, O, n, P, d, Q, R, o, p, q, S, T, U int32
	var V, r, W, e, s, X, Y, Z, aa, t, ab, u, ac, f, ad, v int32
	var ae, af, w, ag, ah, x, ai, y, aj, ak, z, al, am, an, A, ao int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn13440(m, l0, l1, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	F = Fn13649(m, l0, b, 65539, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto h
	}
	if l0 == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+1004))
	if j != 0 {
		c = j
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l != 0 {
		c = l
		goto f
	}
e:
	c = 0
f:
	K = Fn16455(m, c, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K < 0 {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+116))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+40))
	o = R & 8
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p < 772 {
		goto b
	}
	if p == 65536 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if q == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)+12))
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if S == T {
		goto b
	}
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn14960(m, 8975438, 1672, 8786691)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = 0
	Fn13931(m, l0, 47, 261, r, r)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		return 0
	}
a:
	return 0
g:
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8975438, 1649, 8786691)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = 0
	Fn13931(m, l0, 47, 248, h, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return 0
h:
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8975438, 1657, 8786691)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = 0
	Fn13931(m, l0, 47, 261, i, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return 0
i:
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8975438, 1665, 8786691)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = 0
	Fn13931(m, l0, 47, 261, n, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 0
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	s = *(*int32)(unsafe.Add(a, uint32(e)+716))
	if s != 0 {
		goto j
	}
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if Y == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+720))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Z == aa {
		goto c
	}
	if o != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if t < 772 {
		goto d
	}
	if t == 65536 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	u = ab & 255
	if uint32(u) <= 14 {
		goto l
	}
	f = 0
m:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	v = *(*int32)(unsafe.Add(a, uint32(ad)+716))
	if v == 0 {
		goto n
	}
	if f != 0 {
		goto o
	}
p:
	Fn14959(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn14960(m, 8975438, 1698, 8786691)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	z = 0
	Fn13931(m, l0, 47, 218, z, z)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	return 0
j:
	X = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+720)) = X
	goto k
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+608)) = b
	return 1
d:
	Fn14959(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn14960(m, 8975438, 1707, 8786691)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	A = 0
	Fn13931(m, l0, 47, 197, A, A)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	return 0
l:
	ac = *(*int32)(unsafe.Add(a, uint32(g+u<<2)+840))
	f = ac
	goto m
n:
	Fn14959(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn14960(m, 8975438, 1688, 8786691)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	w = 0
	Fn13931(m, l0, 80, 786691, w, w)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return 0
o:
	ah = *(*int32)(unsafe.Add(a, uint32(v)+52))
	x = ah & 255
	if uint32(x) <= 14 {
		goto q
	}
	y = 0
r:
	if y == f {
		goto c
	}
	goto p
q:
	ai = *(*int32)(unsafe.Add(a, uint32(g+x<<2)+840))
	y = ai
	goto r
}
func Fn14040(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var ai, d, k, u, g, v, b, w, l, x, y, z, A, B, e, C int32
	var n, aj, ak, al, am, o, D, E, F, G, H, p, I, an, J, K int32
	var L, N, q, c, f, r, O, P, Q, ao, R, S, ap, T, U, V int32
	var W, X, Y, Z, h, i, aa, ab, aq, ac, ad, ar, ae, af, s, ag int32
	var j int32
	var t, ah int64
	ai = m.G0
	d = ai - 16
	t = l1
	k = 7
	u = 0
d:
	g = base.I32_wrap_i64(t)
	*(*uint8)(unsafe.Add(a, uint32(d+8+k))) = uint8(g)
	v = 1
	b = u + v
	ah = int64(uint64(t) >> 8)
	if ah != 0 {
		t = ah
		k = k - v
		u = b
		goto d
	}
	if b != 0 {
		goto e
	}
	if l0 == 0 {
		j = 1
		goto a
	}
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ao)
	return 1
a:
	return j
c:
	if b == 1 {
		j = r
		goto a
	}
	Y = 2
	Z = U
	h = X - Y
	i = W - Y
	aa = V
f:
	ab = 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h+ab))))
	ac = 255
	ad = aa + (aq^c)&ac
	*(*uint8)(unsafe.Add(a, uint32(i+ab))) = uint8(ad)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ae = 8
	af = (ar^c)&ac + int32(uint32(ad)>>(uint(ae)%32))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(af)
	s = 2
	ag = Z - s
	if ag != 0 {
		Z = ag
		h = h - s
		i = i - s
		aa = int32(uint32(af) >> (uint(ae) % 32))
		goto f
	}
	j = r
	goto a
g:
	R = b - 1
	S = R + Q
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	T = P + (ap ^ c&255)
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(T)
	U = R
	V = int32(uint32(T) >> 8)
	W = S
	X = d + 15
	goto c
e:
	if l2 == 0 {
		goto h
	}
	l = 255
	if 128 < uint32(g&l) {
		goto i
	}
	if g&255 != 128 {
		goto j
	}
	if 2 <= uint32(b) {
		goto k
	}
	q = 0
l:
	c = 0 - q
	f = q
b:
	r = f + b
	if l0 == 0 {
		j = r
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(c)
	O = 1
	P = c & O
	Q = l0 + f
	if b&O != 0 {
		goto g
	}
	U = b
	V = P
	W = Q + b
	X = d + 16
	goto c
h:
	w = 0
	c = w
	f = base.B2i32(base.I32_extend8_s(g) < w)
	goto b
i:
	c = l
	f = 1
	goto b
j:
	c = l
	f = 0
	goto b
k:
	x = 1
	y = b - x
	z = 3
	A = y & z
	B = 0
	if uint32(z) <= uint32(b-2) {
		goto m
	}
	F = B
	G = x
n:
	H = A
	p = G + d - b + 16
	I = F
o:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	J = I | an
	K = 1
	L = H - K
	if L != 0 {
		H = L
		p = p + K
		I = J
		goto o
	}
	N = J
p:
	q = base.B2i32(N != 0)
	goto l
m:
	e = d - b + 20
	C = B
	n = 0
q:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e-1))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e-2))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e-3))))
	o = aj | (ak | (al | (C | am)))
	D = 4
	E = n + D
	if y&-4 != E {
		e = e + D
		C = o
		n = E
		goto q
	}
	if A == 0 {
		N = o
		goto p
	}
	F = o
	G = n + 5
	goto n
}
func Fn14429(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, v, w, x, y, z, A, d, i, j, k, l, n, e, g, o int32
	var B, p, C, q, r, s, D, E, F, t, f, u, G, H, I, J int32
	var b, c, K int32
	h = 0
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < h {
		goto e
	}
	if l1 == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if A == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	s = Fn14430(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if E == 0 {
		b = s
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = base.B2i32(F == 0)
	c = s
b:
	K = m.G0
	m.G0 = K + 32
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = 1
	goto b
g:
	y = Fn14348(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		c = y
		goto b
	}
c:
	return 0
a:
	c = b
	goto b
d:
	if f != u {
		b = d
		goto a
	}
	G = Fn14345(m, l0, f+1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if G == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(J+f<<2))) = t
	b = d
	goto a
h:
	d = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i <= 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = k + l1
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	if uint32(k) <= uint32(l) {
		b = d
		goto a
	}
	n = 1
	e = n
	g = 4
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o <= e {
		t = n
		f = e
		u = o
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = B + g
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	q = 1
	r = C + q
	*(*int32)(unsafe.Add(a, uint32(p))) = r
	if r == 0 {
		e = e + q
		g = g + 4
		goto k
	}
	b = d
	goto a
j:
	t = l1
	f = h
	u = i
	goto d
i:
	c = 0
	goto b
}
func Fn14430(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, w, l, x, y, n, z, A, B, b, c, C, o, p, q, r int32
	var g, s, t, h, u, d, i, e, f, v, D, j int32
	k = 0
	if l1 == k {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if C != 1 {
		goto b
	}
	if uint32(l1) <= uint32(c) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1 - c
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	return o
e:
	return 1
a:
	return j
f:
	l = Fn14348(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if l == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if y != 0 {
		n = 1
		goto i
	}
	n = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	j = l
	goto a
c:
	return 0
h:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	A = Fn14429(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	return A
b:
	if uint32(l1) <= uint32(c) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c - l1
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p != 0 {
		goto k
	}
	r = 1
	g = b + 4
	s = r
l:
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	t = s + 1
	h = g + 4
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if u == 0 {
		g = h
		s = t
		goto l
	}
	d = r
	i = h
	e = u
	f = t
d:
	*(*int32)(unsafe.Add(a, uint32(i))) = e - d
	v = 1
	if d != e {
		j = v
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f != D-1 {
		j = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	return 1
j:
	d = l1
	i = b
	e = c
	f = k
	goto d
k:
	q = 1
	d = q
	i = b + 4
	e = p
	f = q
	goto d
}
func Fn16286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, B, C, D, E, o, F, G, H, I, p, f, J, g, K, L int32
	var N, q, h, O, P, Q, c, R, S, T, U, i, j, k, V, W int32
	var r, X, Y, Z, s, t, u, aa, l, ab, ac, ad, n, ae, af, b int32
	var ag, ah, v, ai, aj, ak, al, am, w, an, x, ao, ap, y, aq, ar int32
	var as, at, au, z, av, A, aw, ax, d, ay int32
	_, _, _, _, _ = F, L, P, ae, aw
	e = 0
	B = m.G0
	m.G0 = B - 32
	C = m.G0
	if C < e {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if base.B2i32(E == 1) == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto i
	}
	A = o
j:
	d = A
b:
	ay = m.G0
	m.G0 = ay + 32
	return d
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d = 0
	goto b
k:
	aw = Fn14966(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = 0
	goto b
i:
	F = Fn14963(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if base.B2i32(I == 1) == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p != 0 {
		n = p
		goto d
	}
	f = Fn15762(m, l0, 5)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+36))
	K = *(*int32)(unsafe.Add(a, uint32(f)+40))
	L = Fn14963(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if g != 0 {
		goto l
	}
	q = 9125979
m:
	h = Fn16270(m, l0, q, K)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn14964(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if h == 0 {
		goto n
	}
	c = Fn16274(m, h, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn16273(m, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if c == 0 {
		goto o
	}
	T = Fn16276(m, c, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto p
	}
	i = c
	j = 563
	k = 108
e:
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8987293, j, 8932695)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 36, k, r, r)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = i
f:
	Fn16275(m, l)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	ac = Fn14965(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if 0 < ac {
		goto k
	}
	n = 0
d:
	ae = Fn14964(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	b = Fn16292(m, l0, n, 256, 3600)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if b == 0 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(ah)+52))
	if v != 0 {
		goto r
	}
	Fn14959(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn14960(m, 8985716, 98, 8760585)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 6, 213, w, w)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	x = 0
s:
	if x == 0 {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if base.B2i32(at == 1) == 0 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b
	A = b
	goto j
a:
	return 0
l:
	q = g
	goto m
p:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if base.B2i32(Z == 1) == 0 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if s != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c
	t = c
	u = 0
y:
	Fn16275(m, u)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = t
	goto d
n:
	if g == 0 {
		l = e
		goto f
	}
	i = e
	j = 553
	k = 144
	goto e
o:
	i = e
	j = 559
	k = 143
	goto e
w:
	l = c
	goto f
x:
	t = s
	u = c
	goto y
q:
	d = 0
	goto b
r:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aj = m.T0[v].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	x = aj
	goto s
t:
	Fn14959(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn14960(m, 8987293, 757, 8400180)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	y = 0
	Fn14961(m, 6, 212, y, y)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn16275(m, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = 0
	goto b
u:
	Fn16275(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = 0
	goto b
v:
	Fn16275(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = z
	goto b
}
func Fn16414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, S, d, T, U, w, V, x, b, W, e, y, z, c, k, X int32
	var f, g, A, B, Y, C, Z, D, aa, l, n, h, o, E, ab, F int32
	var G, H, ac, ad, i, ae, j, I, af, ag, p, J, q, K, ah, L int32
	var N, O, P, r, Q, s, ai, t, R, aj, ak, al, u int32
	v = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = S | 4
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = Fn14391(m, l1, l1, d, aj, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	u = ak
b:
	return u
d:
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8985575, 172, 8419233)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 3, 107, w, w)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		u = 0
		goto b
	}
a:
	return 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b <= W {
		goto f
	}
g:
	ac = Fn14399(m, l1, l1, d, x, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	i = 0
	ae = m.G0
	j = ae - 16
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i < I {
		goto h
	}
	s = i
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if s != 0 {
		goto j
	}
	t = -1
k:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	R = t ^ -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ai & R
	u = ac
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b == 0 {
		goto c
	}
	y = b & 3
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 4 <= uint32(b) {
		goto l
	}
	n = v
m:
	h = z + n<<2
	o = n - e
	E = y
n:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ab & (o >> 31)
	F = 1
	G = E - F
	if G != 0 {
		h = h + 4
		o = o + F
		E = G
		goto n
	}
c:
	if b-e < 0 {
		goto o
	}
	H = b
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = H
	goto g
l:
	c = z
	k = v
q:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	f = k + (0 - e)
	g = 31
	*(*int32)(unsafe.Add(a, uint32(c))) = X & (f >> (uint(g) % 32))
	A = 4
	B = c + A
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = Y & ((f + 1) >> (uint(g) % 32))
	C = c + 8
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = Z & ((f + 2) >> (uint(g) % 32))
	D = c + 12
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aa & ((f + 3) >> (uint(g) % 32))
	l = k + A
	if b&-4 != l {
		c = c + 16
		k = l
		goto q
	}
	if y == 0 {
		goto c
	}
	n = l
	goto m
o:
	H = e
	goto p
h:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = ag
	J = i
	q = i
r:
	K = 0
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	L = base.B2i32(ah != K) & base.B2i32(q < af)
	N = K - L
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = N
	O = 1
	P = L - O
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = P
	r = q + O
	Q = P&J | N&r
	if r != I {
		p = p + 4
		J = Q
		q = r
		goto r
	}
	s = Q
	goto i
j:
	t = 0
	goto k
}
func Fn16510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, Y, Z, E, aa, c, F, d, G, q, i, r, H, ab, I, e int32
	var s, j, ac, ad, ae, k, t, af, J, K, u, f, v, g, L, w int32
	var N, O, l, n, P, Q, ag, R, x, S, ah, T, y, U, ai, V int32
	var aj, o, ak, al, am, W, an, b, ao, h, ap, z, aq, ar, as, A int32
	var at, au, av, aw, ax, ay, az, B, aA, aB, aC, aD, C, aE, X, p int32
	var aF, aG int32
	if l1 == 0 {
		goto e
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if D == 0 {
		goto e
	}
	c = l1
	F = D
	d = l1
i:
	G = F & 255
	if G == 58 {
		goto f
	}
	if G == 0 {
		goto f
	}
	p = c
b:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aF != 0 {
		goto j
	}
	return 1
e:
	Fn14959(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn14960(m, 8977988, 173, 8594078)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	E = 0
	Fn14961(m, 11, 113, E, E)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		return 0
	}
a:
	return 0
f:
	q = d + 1
	if c == d {
		p = q
		goto b
	}
	i = d - c
	r = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if H == r {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ab
l:
	if I <= 0 {
		y = r
		goto g
	}
	e = r
m:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = 0
	if s == j {
		k = j
		goto c
	}
	if e < 0 {
		k = j
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac <= e {
		k = j
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+e<<2)))
	k = ae
c:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	af = Fn27955(m, t)
	a = m.M
	if af == i {
		goto n
	}
o:
	x = e + 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if S == 0 {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(S)))
	T = ah
q:
	if x < T {
		e = x
		goto m
	}
	y = x
g:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if U == 0 {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(U)))
	V = ai
s:
	if y < V {
		p = q
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aj != 0 {
		goto h
	}
	o = Fn16444(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if o != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	if o != 0 {
		goto h
	}
	Fn14959(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn14960(m, 8977988, 198, 8594078)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	W = 0
	Fn14961(m, 11, 524303, W, W)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	return 0
k:
	I = -1
	goto l
n:
	if i == 0 {
		goto v
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if J == 0 {
		goto w
	}
	K = 1
	u = t + K
	f = c
	v = i - K
	g = J
x:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if g != L {
		l = f
		n = g
		goto d
	}
	if L == 0 {
		l = f
		n = g
		goto d
	}
	if v == 0 {
		l = f
		n = g
		goto d
	}
	w = 1
	N = f + w
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if O != 0 {
		u = u + w
		f = N
		v = v - w
		g = O
		goto x
	}
	l = N
	n = 0
d:
	P = l
	Q = n
y:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	R = Q - ag
z:
	if R == 0 {
		y = e
		goto g
	}
	goto o
v:
	R = 0
	goto z
w:
	P = c
	Q = 0
	goto y
p:
	T = -1
	goto q
r:
	V = -1
	goto s
h:
	b = Fn15838(m, 12, 8977988, 202)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if b != 0 {
		goto A
	}
	X = 0
B:
	return X
t:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 10416
	goto u
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	h = Fn16447(m, 10420)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if h != 0 {
		goto C
	}
D:
	if h != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	z = Fn15853(m, c, i, 8977988, 207)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		goto G
	}
H:
	Fn15841(m, z, 8977988, 151)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A != 0 {
		goto I
	}
J:
	Fn16460(m, A, 10419)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn15841(m, b, 8977988, 153)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	return 0
C:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 10421
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 10418
	goto F
K:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = Fn16457(m, av, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		p = q
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15841(m, ay, 8977988, 151)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B != 0 {
		goto L
	}
M:
	Fn16460(m, B, 10419)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn15841(m, b, 8977988, 153)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn14960(m, 8977988, 214, 8594078)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	C = 0
	Fn14961(m, 11, 524303, C, C)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	X = C
	goto B
G:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ar != 0 {
		goto K
	}
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 10418
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 10418
	goto M
j:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	c = p
	F = aG
	d = d + 1
	goto i
}
func Fn19176(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, x, q, t, u, n, l, b, c, d, e, f, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S int32
	var T, g, h, i, j, k, v, w, p, U, V, W, r int32
	var s int64
	o = 0
	x = m.G0
	q = x - 16
	m.G0 = q
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l1))) = s
	t = 1
	if l0 == o {
		r = t
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == 0 {
		r = t
		goto c
	}
	n = l0
	l = u
	b = o
	c = o
	d = o
	e = o
	f = o
e:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch y - 100 {
	case 0:
		goto f
	default:
		g = b
		h = c
		i = d
		j = e
		k = f
	case 12:
		goto g
	case 14:
		goto h
	}
a:
	v = n + 20
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != 0 {
		n = v
		l = w
		b = g
		c = h
		d = i
		e = j
		f = k
		goto e
	}
	r = t
c:
	m.G0 = q + 16
	return r
i:
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	Fn14960(m, 8965800, p, 8611538)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = l
	Fn14961(m, 57, 252, 8908320, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	r = 0
	goto c
b:
	goto i
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if K != 101 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if L != 115 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	if N != 101 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if O != 101 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	if P != 100 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	if Q != 95 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l)+7)))
	switch R - 114 {
	case 0:
		goto j
	default:
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	case 2:
		goto k
	}
g:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if F != 114 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if G != 111 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	switch H - 112 {
	case 0:
		goto l
	default:
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	case 6:
		goto m
	}
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if z != 105 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if A != 103 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	if B != 101 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if C != 115 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	if D != 116 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	if E != 0 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = n
		g = n
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	p = 418
	goto b
m:
	J = Fn27948(m, 8824594, l+4)
	a = m.M
	if J != 0 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	if d != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = n
	g = b
	h = c
	i = n
	j = e
	k = f
	goto a
l:
	I = Fn27948(m, 8549528, l+4)
	a = m.M
	if I != 0 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = n
		g = b
		h = n
		i = d
		j = e
		k = f
		goto a
	}
	p = 446
	goto b
n:
	p = 457
	goto b
k:
	T = Fn27948(m, 8715157, l+8)
	a = m.M
	if T != 0 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	if f != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = n
	g = b
	h = c
	i = d
	j = e
	k = n
	goto a
j:
	S = Fn27948(m, 8501187, l+8)
	a = m.M
	if S != 0 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+24)) = n
		g = b
		h = c
		i = d
		j = n
		k = f
		goto a
	}
	p = 499
	goto b
o:
	p = 510
	goto b
d:
	return 0
}
func Fn19197(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, x, q, t, u, n, l, b, c, d, e, f, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S int32
	var T, g, h, i, j, k, v, w, p, U, V, W, r int32
	var s int64
	o = 0
	x = m.G0
	q = x - 16
	m.G0 = q
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l1))) = s
	t = 1
	if l0 == o {
		r = t
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == 0 {
		r = t
		goto c
	}
	n = l0
	l = u
	b = o
	c = o
	d = o
	e = o
	f = o
e:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch y - 100 {
	case 0:
		goto f
	default:
		g = b
		h = c
		i = d
		j = e
		k = f
	case 12:
		goto g
	case 14:
		goto h
	}
a:
	v = n + 20
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != 0 {
		n = v
		l = w
		b = g
		c = h
		d = i
		e = j
		f = k
		goto e
	}
	r = t
c:
	m.G0 = q + 16
	return r
i:
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	Fn14960(m, 8967135, p, 8612142)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = l
	Fn14961(m, 57, 252, 8908320, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	r = 0
	goto c
b:
	goto i
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if K != 101 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if L != 115 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	if N != 101 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if O != 101 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	if P != 100 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	if Q != 95 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l)+7)))
	switch R - 114 {
	case 0:
		goto j
	default:
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	case 2:
		goto k
	}
g:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if F != 114 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if G != 111 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	switch H - 112 {
	case 0:
		goto l
	default:
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	case 6:
		goto m
	}
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if z != 105 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if A != 103 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	if B != 101 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if C != 115 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	if D != 116 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	if E != 0 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = n
		g = n
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	p = 418
	goto b
m:
	J = Fn27948(m, 8824594, l+4)
	a = m.M
	if J != 0 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	if d != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = n
	g = b
	h = c
	i = n
	j = e
	k = f
	goto a
l:
	I = Fn27948(m, 8549528, l+4)
	a = m.M
	if I != 0 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = n
		g = b
		h = n
		i = d
		j = e
		k = f
		goto a
	}
	p = 446
	goto b
n:
	p = 457
	goto b
k:
	T = Fn27948(m, 8715157, l+8)
	a = m.M
	if T != 0 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	if f != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = n
	g = b
	h = c
	i = d
	j = e
	k = n
	goto a
j:
	S = Fn27948(m, 8501187, l+8)
	a = m.M
	if S != 0 {
		g = b
		h = c
		i = d
		j = e
		k = f
		goto a
	}
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+24)) = n
		g = b
		h = c
		i = d
		j = n
		k = f
		goto a
	}
	p = 499
	goto b
o:
	p = 510
	goto b
d:
	return 0
}
func Fn20176(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	a := m.M
	var l, n, J, o, h, K, d, p, L, N, q, O, r int64
	var P, b, s, Q, R, t, S, u, T, U, v, V, i, w, x, W int32
	var X, y, Y, j, z, A, Z, aa, B, ab, k, C, ac, ad, D, ae int32
	var af, E, ag, F, G, f, g, e, ah, ai, H, I, c int32
	l = 0
	P = m.G0
	b = P - 16
	m.G0 = b
	n = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if n == l {
		goto c
	}
	o = 1
	h = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+156)))
	K = base.I64_div_s(n-o, h)
	d = (K + o) * h
	p = h
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = d
	if l2 < d+p {
		c = 101
		goto a
	}
	if l1 == 0 {
		goto e
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	t = m.T0[R].(func(*base.Module, int32, int32, int32, int64) int32)(m, s, b+4, 8, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if t != 0 {
		c = t
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+4))
	if N != -2926318169871755815 {
		c = 101
		goto a
	}
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	v = m.T0[U].(func(*base.Module, int32, int32, int32, int64) int32)(m, u, b+12, 4, d+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if v != 0 {
		c = v
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = 8
	*(*int32)(unsafe.Add(a, uint32(l3))) = int32(uint32((i^base.I32_rotr(i, int32(16)))&-16711936)>>(uint(w)%32)) ^ base.I32_rotr(i, w)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	y = m.T0[X].(func(*base.Module, int32, int32, int32, int64) int32)(m, x, b+12, 4, d+12)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if y != 0 {
		c = y
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = int32(uint32((j^base.I32_rotr(j, int32(16)))&-16711936)>>(uint(z)%32)) ^ base.I32_rotr(j, z)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	B = m.T0[aa].(func(*base.Module, int32, int32, int32, int64) int32)(m, A, b+12, 4, d+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if B != 0 {
		c = B
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = 8
	*(*int32)(unsafe.Add(a, uint32(l4))) = int32(uint32((k^base.I32_rotr(k, int32(16)))&-16711936)>>(uint(C)%32)) ^ base.I32_rotr(k, C)
	q = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if q != 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	D = Fn20178(m, ad, d+20, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if D != 0 {
		c = D
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	E = Fn20178(m, af, d+24, b+12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if E != 0 {
		c = E
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if F == 0 {
		goto i
	}
	f = F
j:
	g = 101
	if uint32(f-65537) < 4294902271 {
		c = g
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(e-65537) < 4294901791 {
		c = g
		goto a
	}
	if (f+131071)&f != 0 {
		c = g
		goto a
	}
	if (e+131071)&e != 0 {
		c = g
		goto a
	}
	ah = Fn20117(m, l0, b+12, -1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = e
	O = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	H = e
	I = ah
	r = O
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = r + base.I64_extend_i32_u(H)
	c = I
a:
	m.G0 = b + 16
	return c
c:
	J = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+156)))
	d = l
	p = J
	goto d
e:
	L = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if d == L {
		goto g
	}
	goto f
b:
	return 0
h:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	H = ac
	I = 0
	r = q
	goto k
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	f = G
	goto j
}
func Fn20515(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, x, i, y, z, b, A, B, C, D, j, E, k, F, l, n int32
	var d, G, o, p, H, I, J, K, q, L, N, O, e, P, Q, R int32
	var S, T, f, U, V, W, g, X, Y, Z, aa, h, c, ab, ac, ad int32
	var r, ae int32
	var s, t, u, v int64
	_ = V
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, _consts[74]))
	if i == 0 {
		goto d
	}
	y = m.T0[i].(func(*base.Module, int32) int32)(m, 300)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if A != 0 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if B != 0 {
		goto b
	}
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if 0 < D {
		goto g
	}
h:
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(j)
	E = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = E + 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if k == j {
		goto b
	}
	Fn19917(m, k, 8397341, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 7
	n = *(*int32)(unsafe.Add(a, uint32(l)+168))
	if n == 0 {
		goto b
	}
	d = n
i:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 7
	G = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = G + 1
	o = *(*int32)(unsafe.Add(a, uint32(d)+168))
	if o != 0 {
		d = o
		goto i
	}
b:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.T0[l1].(func(*base.Module, int32, int32))(m, ac, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	r = 0
j:
	ae = m.G0
	m.G0 = ae + 32
	return r
f:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, _consts[75]))
	if J != 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, _consts[76]))
	Z = m.T0[Y].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = Z
m:
	if h == 0 {
		goto b
	}
	c = h
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = c
	r = l2
	goto j
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 1
	goto h
k:
	H = Fn19876(m, p, 12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = H
	goto m
l:
	K = *(*int32)(unsafe.Add(a, _consts[77]))
	q = m.T0[K].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[78]))
	if uint32(N) <= 11 {
		goto n
	}
o:
	s = *(*int64)(unsafe.Add(a, _consts[79]))
	if s <= 0 {
		goto c
	}
	t = base.I64_extend_i32_s(q)
	u = int64(*(*uint32)(unsafe.Add(a, _consts[80])))
	if s-t <= u {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 0
c:
	O = *(*int32)(unsafe.Add(a, _consts[76]))
	e = m.T0[O].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[82]))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[80]))
	f = R + T
	*(*int32)(unsafe.Add(a, _consts[80])) = f
	U = *(*int32)(unsafe.Add(a, _consts[83]))
	if uint32(U) < uint32(f) {
		goto q
	}
r:
	V = 25702052
	W = *(*int32)(unsafe.Add(a, _consts[84]))
	g = W + 1
	*(*int32)(unsafe.Add(a, _consts[84])) = g
	X = *(*int32)(unsafe.Add(a, _consts[85]))
	if uint32(g) <= uint32(X) {
		c = e
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = g
	c = e
	goto e
n:
	*(*int32)(unsafe.Add(a, _consts[78])) = 12
	goto o
p:
	*(*int32)(unsafe.Add(a, _consts[81])) = 1
	v = *(*int64)(unsafe.Add(a, _consts[86]))
	if v == 0 {
		goto c
	}
	if v-t <= u {
		goto b
	}
	goto c
q:
	*(*int32)(unsafe.Add(a, _consts[83])) = f
	goto r
}
func Fn20705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, u, v, w, j, R, x, d, S, y, T, U, z, V, A, W int32
	var X, e, B, Y, b, Z, aa, f, C, D, E, k, F, G, H, I int32
	var l, ab, n, c, J, ac, ad, K, L, o int32
	var N, p, q, O, g, r, P, s, Q, t, h int64
	i = l2
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v <= u {
		goto f
	}
	e = u
g:
	B = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i&2 == 0 {
		goto h
	}
i:
	b = e*48 + Y
	if l1 == 0 {
		goto j
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if aa&8 == 0 {
		n = 1
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	p = base.I64_extend_i32_s(f)
	if 8 <= uint32(f) {
		goto k
	}
	if uint32(f) < 2 {
		n = 65266
		goto a
	}
	H = 40
	s = p
l:
	Q = s << 1
	I = H - 10
	if uint64(s) < 4 {
		H = I
		s = Q
		goto l
	}
	l = I
	t = Q
b:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(t)&7<<1)+uint32(_consts[87]))))
	n = l + ab - 280
a:
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(n)
	c = l1
m:
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if J&532480 == 0 {
		o = c
		goto c
	}
	if J&524288 != 0 {
		goto n
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ad != 114 {
		o = c
		goto c
	}
	K = c + 12
o:
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L != 0 {
		c = L
		goto m
	}
p:
	o = 0
c:
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	return e
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	x = *(*int32)(unsafe.Add(a, uint32(R)))
	N = base.I64_extend_i32_u(v * 96)
	d = Fn19876(m, x, N|16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	if d == 0 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+64))
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = N
	z = d + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = d
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = V * 48
	if A != 0 {
		goto r
	}
s:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = W << 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = X
	goto g
d:
	return 0
q:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y
	if l1 == y {
		goto e
	}
	if i&1 == 0 {
		goto e
	}
	Fn19857(m, x, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = w
	return 0
r:
	base.MemoryCopy(m, z, w, A)
	goto s
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B
	goto i
j:
	Z = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(Z)
	goto p
k:
	C = 40
	if 256 <= uint32(f) {
		goto t
	}
	k = C
	g = p
u:
	if uint64(g) < 16 {
		l = k
		t = g
		goto b
	}
	F = k
	r = g
v:
	P = int64(uint64(r) >> 1)
	G = F + 10
	if 31 < uint64(r) {
		F = G
		r = P
		goto v
	}
	l = G
	t = P
	goto b
t:
	D = C
	q = p
w:
	O = int64(uint64(q) >> 4)
	E = D + 40
	if 4095 < uint64(q) {
		D = E
		q = O
		goto w
	}
	k = E
	g = O
	goto u
n:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	K = ac + 8
	goto o
}
func Fn20808(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, v, w, c, r, o, s, p, x int64
	var y, d, e, i, z, A, t, f, B, C, D, E, j, k, F, l int32
	var G, H, I, J, K, L, N, O, P, Q, R, S, T, g, U, V int32
	var W, X int32
	var q, Y, Z, b, u, aa, h float64
	_, _, _, _ = E, I, O, Q
	n = 0
	y = m.G0
	d = y - 32
	m.G0 = d
	if l1 == 2 {
		goto g
	}
	p = n
h:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(k))%64)&-6148914691236517206 != 0 {
		goto c
	}
	if k&8 != 0 {
		goto i
	}
	if k&36 != 0 {
		goto j
	}
	if k&18 == 0 {
		b = float64(0)
		goto d
	}
	Z = Fn19869(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	b = Z
d:
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = b
	if base.F64_gt(base.F64_abs(b), float64(4.503599627370496e+15)) != 0 {
		h = b
		goto e
	}
	if p == 0 {
		goto k
	}
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = b
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(p)
	l = Fn19881(m, 8772090, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if l == 0 {
		goto l
	}
	I = Fn20121(m, l, d+24)
	a = m.M
	J = *(*int32)(unsafe.Add(a, _consts[75]))
	if J != 0 {
		goto m
	}
n:
	S = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[S].(func(*base.Module, int32))(m, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(d)+24))
	h = aa
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if U&144 != 0 {
		goto o
	}
	W = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(W)
f:
	if base.F64_ne(h, h) != 0 {
		goto c
	}
	X = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(X)
	*(*float64)(unsafe.Add(a, uint32(g))) = h
c:
	m.G0 = d + 32
	return
g:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(i))%64)&-6148914691236517206 != 0 {
		goto c
	}
	if i&36 != 0 {
		goto p
	}
	if i&8 != 0 {
		goto q
	}
	if i&18 == 0 {
		c = n
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if z == 0 {
		c = n
		goto b
	}
	A = m.G0
	t = 16
	f = A - t
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	E = Fn20042(m, B, f+8, C, D)
	a = m.M
	w = *(*int64)(unsafe.Add(a, uint32(f)+8))
	m.G0 = f + t
	c = w
b:
	r = 0
	if r < c {
		goto r
	}
	o = r
s:
	if 30 <= o {
		goto t
	}
	s = o
u:
	p = s
	goto h
p:
	v = *(*int64)(unsafe.Add(a, uint32(e)))
	c = v
	goto b
q:
	q = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(q, float64(-9.223372036854775e+18)) != 0 {
		goto v
	}
	if base.F64_gt(q, float64(9.223372036854775e+18)) != 0 {
		goto w
	}
	c = base.I64_trunc_sat_f64_s(q)
	goto b
v:
	c = int64(-9223372036854775807 - 1)
	goto b
w:
	c = 9223372036854775807
	goto b
r:
	o = c
	goto s
t:
	s = 30
	goto u
i:
	Y = *(*float64)(unsafe.Add(a, uint32(j)))
	b = Y
	goto d
j:
	x = *(*int64)(unsafe.Add(a, uint32(j)))
	b = base.F64_convert_i64_s(x)
	goto d
a:
	return
k:
	if base.F64_lt(b, float64(0)) != 0 {
		goto x
	}
	u = float64(0.5)
y:
	h = base.F64_convert_i64_s(base.I64_trunc_sat_f64_s(base.F64_add(b, u)))
	goto e
x:
	u = float64(-0.5)
	goto y
l:
	Fn19997(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
m:
	K = *(*int32)(unsafe.Add(a, _consts[82]))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 25702016
	P = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = P - L
	Q = 25702052
	R = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, _consts[84])) = R - 1
	goto n
o:
	Fn19922(m, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn20902(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Y, b, Z, aa, c, ab, ac, ad, q, ae, r, s, af, t, j, u int32
	var v, w, x, y, ag, ah, ai, aj, ak, k, al, z, A, am, B, an int32
	var C, D, d, E, ao, e, ap, F, G, aq, ar, H, I, as, at, au int32
	var av, aw, l, J, h, K, ax, ay, az, aA, aB, aC, aD, aE, aF, L int32
	var N, aG, aH, aI, aJ, aK, g, i, O, aL, n, aM, aN, aO, aP, aQ int32
	var aR, aS, P, aT, Q, o, R, S, T, aU, U, aV, aW, aX, aY, aZ int32
	var p, a0 int32
	var V, f, W, a1, a2 int64
	var X float64
	Y = m.G0
	b = Y - 80
	m.G0 = b
	Z = Fn20897(m, l0, l1, l2, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto b
	}
	c = b + 32
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if ab != 0 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if ac == 0 {
		goto d
	}
	V = *(*int64)(unsafe.Add(a, uint32(c)))
	if 464269060800000 <= uint64(V) {
		goto e
	}
	W = base.I64_div_u_s(V+43200000, int64(86400000))
	q = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(W), float64(32044.75)), float64(36524.25)))
	ae = base.I32_div_s(q+48, int32(-4))
	r = base.I32_wrap_i64(W) + q + ae + 1498
	s = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(r), float64(-122.1)), float64(365.25)))
	af = base.I32_div_u_s(s&32767*36525, int32(100))
	t = r - af
	j = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(t), float64(30.6001)))
	if j < 14 {
		goto f
	}
	u = -13
g:
	v = u + j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(j), float64(30.6001)))
	if 2 < v {
		goto h
	}
	w = -4715
i:
	x = w + s
	y = 8
j:
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+41)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(c+y))) = x
c:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	if ah == 0 {
		goto k
	}
l:
	B = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(B)
	an = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(an)
	C = 58
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = 10
	E = base.I32_div_s(D, d)
	ao = base.I32_rem_s(E, d)
	e = 48
	ap = ao + e
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(ap)
	F = *(*int32)(unsafe.Add(a, uint32(b)+48))
	G = base.I32_div_s(F, d)
	aq = base.I32_rem_s(G, d)
	ar = aq + e
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(ar)
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	I = base.I32_div_s(H, d)
	as = base.I32_rem_s(I, d)
	at = as + e
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(at)
	au = D - E*d + e
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(au)
	av = F - G*d + e
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(av)
	aw = H - I*d + e
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(aw)
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	J = l >> 31
	h = l ^ J - J
	K = base.I32_div_u_s(h, d)
	ax = base.I32_rem_u_s(K, d)
	ay = ax | e
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(ay)
	az = base.I32_div_u_s(h, int32(100))
	aA = base.I32_rem_u_s(az, d)
	aB = aA | e
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aB)
	aC = base.I32_div_u_s(h, int32(1000))
	aD = base.I32_rem_u_s(aC, d)
	aE = aD | e
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aE)
	aF = h - K*d | e
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(aF)
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(C)
	N = base.I32_div_s(L, d)
	aG = L - N*d + e
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aG)
	aH = base.I32_rem_s(N, d)
	aI = aH + e
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aI)
	X = *(*float64)(unsafe.Add(a, uint32(b)+64))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if aJ&4 != 0 {
		goto m
	}
	P = base.I32_trunc_sat_f64_s(X)
	aT = base.I32_div_s(P, int32(10))
	Q = P
	o = 20
	R = 0
	S = aT
n:
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(R)
	T = 10
	aU = base.I32_rem_s(Q, T)
	U = 48
	aV = aU + U
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(aV)
	aW = base.I32_rem_s(S, T)
	aX = aW + U
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(aX)
	if l < 0 {
		goto o
	}
	p = 1
	Fn19995(m, l0, b|p, o-p, p, -1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294969296
	x = 1
	y = 16
	goto j
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	ad = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(ad)
	goto c
f:
	u = -1
	goto g
h:
	w = -4716
	goto i
k:
	Fn20898(m, c)
	a = m.M
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+42)) = uint8(ai)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	ak = aj & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(ak)
	a1 = *(*int64)(unsafe.Add(a, uint32(c)))
	a2 = base.I64_rem_s(a1+43200000, int64(86400000))
	k = base.I32_wrap_i64(a2)
	al = base.I32_div_s(k, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = al
	z = 60000
	A = base.I32_div_s(k, z)
	am = base.I32_rem_s(base.I32_extend16_s(A), int32(60))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = am
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_div(base.F64_convert_i32_s(k-A*z), float64(1000))
	goto l
m:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aK)
	g = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(X, float64(1000)), float64(0.5)))
	i = 10
	O = base.I32_div_s(g, i)
	aL = base.I32_rem_s(O, i)
	n = 48
	aM = aL + n
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(aM)
	aN = base.I32_div_s(g, int32(100))
	aO = base.I32_rem_s(aN, i)
	aP = aO + n
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(aP)
	aQ = g - O*i + n
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(aQ)
	aR = base.I32_div_s(g, int32(1000))
	aS = base.I32_div_s(g, int32(10000))
	Q = aR
	o = 24
	R = 46
	S = aS
	goto n
o:
	aY = 45
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aY)
	Fn19995(m, l0, b, o, 1, -1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21040(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, d, c, x, y, j, z, A, B, e, C, k, D, E, F int32
	var l, n, h, G, H, I, o, p, J, K, q, r, L, N, s, i int32
	var O, P, Q, t, R, S, g, T, U, u, V, W, f int32
	var v, X, Y, Z, aa, ab int64
	w = m.G0
	b = w - 160
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int64)(unsafe.Add(a, uint32(x)+40))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn21013(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if k == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 0
	E = Fn20067(m, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if l != 0 {
		goto g
	}
	n = E
h:
	h = n
i:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(H)+40)) = v
	if h != 0 {
		f = h
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int64)(unsafe.Add(a, uint32(c)+8))
	o = 8998211
	*(*int32)(unsafe.Add(a, uint32(b+144))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	p = Fn20984(m, I, 0, 9156305, b+128)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if p != 0 {
		f = p
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int64)(unsafe.Add(a, uint32(c)+8))
	q = 8420719
	*(*int32)(unsafe.Add(a, uint32(b+112))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	r = Fn20984(m, K, 0, 9156305, b+96)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if r != 0 {
		f = r
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int64)(unsafe.Add(a, uint32(c)+8))
	s = 8765629
	*(*int32)(unsafe.Add(a, uint32(b+80))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	i = Fn20984(m, N, 0, 9156305, b - -64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if P == 0 {
		g = i
		goto c
	}
	if i != 0 {
		g = i
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int64)(unsafe.Add(a, uint32(c)+8))
	t = 8772285
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	R = Fn20984(m, Q, 0, 9156305, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = R
c:
	T = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if T|g != 0 {
		f = g
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int64)(unsafe.Add(a, uint32(c)+8))
	u = 8460308
	*(*int32)(unsafe.Add(a, uint32(b+16))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	V = Fn20984(m, U, 0, 9156305, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = V
b:
	m.G0 = b + 160
	return f
d:
	j = Fn21025(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if j != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	goto e
a:
	return 0
j:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = v
	f = j
	goto b
f:
	D = *(*int32)(unsafe.Add(a, uint32(e)+44))
	h = D
	goto i
g:
	n = l
	goto h
}
func Fn21543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, d, t, u, v, b, w, g, x, y, z, A, B, C, D, E int32
	var F, G, j, H, I, J, K, L, k, e, l, N, O, P, Q, R int32
	var S, T, h, n, U, V, W, X, Y, Z, aa, ab, ac, ad, o, p int32
	var ae, q, af, ag, ah, ai, aj, ak, r, al, am, an, c, ao, ap, aq int32
	var ar, f, as, at, i, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF int32
	s = m.G0
	d = s - 16
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, _consts[89]))
	u = *(*int32)(unsafe.Add(a, _consts[90]))
	v = *(*int32)(unsafe.Add(a, _consts[91]))
	b = m.T0[v].(func(*base.Module, int32) int32)(m, t+u<<1+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b == 0 {
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23805952
	g = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	x = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g + x
	y = *(*int32)(unsafe.Add(a, _consts[92]))
	if uint32(y) < uint32(l1) {
		goto d
	}
	k = l0
	e = l1
	l = g
e:
	N = *(*int32)(unsafe.Add(a, _consts[93]))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, _consts[93]))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto c
	}
	if e != 0 {
		goto f
	}
g:
	ae = *(*int32)(unsafe.Add(a, _consts[92]))
	if uint32(ae) <= uint32(e) {
		goto h
	}
	q = e
i:
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, _consts[94]))
	m.T0[ag].(func(*base.Module, int32, int32, int32))(m, af, 23802836, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = *(*int32)(unsafe.Add(a, _consts[94]))
	m.T0[aj].(func(*base.Module, int32, int32, int32))(m, ai, 23802837, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	r = q + 1
	al = *(*int32)(unsafe.Add(a, _consts[92]))
	if uint32(r) < uint32(al) {
		q = r
		goto i
	}
	c = b
b:
	m.G0 = d + 16
	if c == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	m.T0[aq].(func(*base.Module, int32, int32, int32))(m, ao, l2, l3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if l4 == 0 {
		goto k
	}
	i = l4
l:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.T0[av].(func(*base.Module, int32, int32))(m, i, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+20))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.T0[az].(func(*base.Module, int32, int32, int32))(m, ax, i, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.T0[aC].(func(*base.Module, int32, int32))(m, i, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, _consts[95]))
	m.T0[aE].(func(*base.Module, int32))(m, c)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		return 0
	}
a:
	return 0
c:
	am = *(*int32)(unsafe.Add(a, _consts[95]))
	m.T0[am].(func(*base.Module, int32))(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = 0
	goto b
d:
	z = *(*int32)(unsafe.Add(a, _consts[93]))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = *(*int32)(unsafe.Add(a, _consts[94]))
	m.T0[D].(func(*base.Module, int32, int32, int32))(m, C, l0, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, _consts[90]))
	j = F + G
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, _consts[96]))
	m.T0[I].(func(*base.Module, int32, int32))(m, j, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, _consts[89]))
	k = j
	e = L
	l = K
	goto e
f:
	h = k
	n = e
m:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	V = U ^ 54
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = *(*int32)(unsafe.Add(a, _consts[94]))
	m.T0[X].(func(*base.Module, int32, int32, int32))(m, W, d+15, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aa = Z ^ 92
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = *(*int32)(unsafe.Add(a, _consts[94]))
	m.T0[ac].(func(*base.Module, int32, int32, int32))(m, ab, d+15, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	o = 1
	p = n - o
	if p != 0 {
		h = h + o
		n = p
		goto m
	}
	goto g
h:
	c = b
	goto b
j:
	return 27
k:
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i = as + at
	goto l
}
func Fn22262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, r, ad, h, s, ae, af, t, u, c, e, v, w, ag, f, ah int32
	var ai, i, x, j, y, z, aj, A, B, C, D, E, F, G, H, g int32
	var I, J, K, ak, L, al, N, O, d, k, l, P, n, Q, R, o int32
	var S, T, U, V, W, X, Y, Z, aa, ab, am, p, q, an, ao, b int32
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	r = Fn22261(m, l0, l1, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if r != 0 {
		b = r
		goto a
	}
	h = 1024
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = h
	s = l2 + 12
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = s
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = h
	u = af
	c = h
	e = l0 + 288
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = u
	if t == 0 {
		goto d
	}
	j = c
	y = e
e:
	z = Fn13281(m, l0+232, 4)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if z == B {
		t = C
		u = A
		c = j
		e = y
		goto c
	}
	D = C
	E = A
	F = z
	G = j
f:
	H = D
	g = F
	I = G
	J = base.B2i32(E == 0)
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = 0
	K = I - H
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = K
	if 2147483647 <= uint32(K+l3) {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if ak == 0 {
		goto i
	}
j:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = O
	if base.B2i32(g == 1)&J == O {
		b = g
		goto a
	}
	d = 0
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if 16384 < uint32(k) {
		b = d
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if l&15 != 8 {
		b = d
		goto a
	}
	P = l & 240
	if 112 < uint32(P) {
		b = d
		goto a
	}
	n = int32(uint32(l) >> 4)
	Q = int32(128) << (uint(n) % 32)
	if uint32(Q) < uint32(k) {
		b = d
		goto a
	}
	R = n << 12
	o = n - 1
	S = P + 8
	T = R ^ -2048
	U = R | 2048
	V = Q
k:
	W = S - 16
	X = 4096
	Y = T + X
	Z = U - X
	if o == 0 {
		goto l
	}
	aa = 1
	ab = int32(uint32(V) >> (uint(aa) % 32))
	if uint32(k) <= uint32(ab) {
		o = o - aa
		S = W
		T = Y
		U = Z
		V = ab
		goto k
	}
l:
	*(*uint8)(unsafe.Add(a, uint32(l2)+12)) = uint8(W)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+13)))
	p = am & 224
	q = 31
	an = base.I32_div_u_s(p+Z, q)
	ao = p | (p - an*q - Y) ^ q
	*(*uint8)(unsafe.Add(a, uint32(l2)+13)) = uint8(ao)
	b = d
a:
	return b
b:
	return 0
d:
	v = 0
	if l3+c < v {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w == 0 {
		goto n
	}
	i = w
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = i + 4
	x = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = x
	j = x + c
	y = i
	goto e
m:
	D = v
	E = 0
	F = -4
	G = c
	goto f
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	f = Fn22183(m, l0, ag+4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(f))) = 0
		*(*int32)(unsafe.Add(a, uint32(e))) = f
		i = f
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	H = ai
	g = -4
	I = c
	J = 1
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 8750951
	return -4
i:
	L = g + 7
	if uint32(L) <= 9 {
		goto p
	}
	N = 8865744
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = N
	goto j
p:
	al = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[97])))
	N = al
	goto q
}
func Fn22729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, e, u, v, c, w, x, i, U, V, W, X, l, y, n int32
	var z, Y, A, Z, B, C, o, D, aa, ab, f, p, E, g, d, q int32
	var F, ac, j, ad, ae, G, af, ag, ah, ai, aj, ak, al, am, an, r int32
	var k, H, I, J, s, K, t, L, ao, ap, aq, N, O, P, Q, R int32
	var S, T int32
	h = 0
	if l3 <= h {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if b == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if e <= 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	B = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	C = e & 3
	o = h
c:
	D = o << 2
	aa = *(*int32)(unsafe.Add(a, uint32(l2+D)))
	ab = *(*int32)(unsafe.Add(a, uint32(D+l1)))
	f = ab
	p = aa
	E = b
d:
	g = 0
	if base.B2i32(uint32(e) < 4) == g {
		goto e
	}
	H = f
	I = g
	J = g
f:
	s = H
	K = C
	t = B + I<<2
	L = J
g:
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ao+ap))))
	N = L + aq
	O = 1
	P = K - O
	if P != 0 {
		s = s + O
		K = P
		t = t + 4
		L = N
		goto g
	}
	Q = N
h:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(Q)
	R = 1
	S = E - R
	if S != 0 {
		f = f + e
		p = p + R
		E = S
		goto d
	}
	T = o + 1
	if T != l3 {
		o = T
		goto c
	}
a:
	return
b:
	u = 3
	v = l3 & u
	if uint32(u) <= uint32(l3-1) {
		goto i
	}
	y = h
j:
	n = l2 + y<<2
	z = v
k:
	if b != 0 {
		goto l
	}
m:
	A = z - 1
	if A != 0 {
		n = n + 4
		z = A
		goto k
	}
	goto a
i:
	c = l2
	w = h
n:
	x = 0
	i = base.B2i32(b == x)
	if i == x {
		goto o
	}
p:
	if i == 0 {
		goto q
	}
r:
	if i == 0 {
		goto s
	}
t:
	if i == 0 {
		goto u
	}
v:
	l = w + 4
	if l3&2147483644 != l {
		c = c + 16
		w = l
		goto n
	}
	if v == 0 {
		goto a
	}
	y = l
	goto j
o:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryFill(m, U, int32(0), b)
	goto p
q:
	V = *(*int32)(unsafe.Add(a, uint32(c+4)))
	base.MemoryFill(m, V, int32(0), b)
	goto r
s:
	W = *(*int32)(unsafe.Add(a, uint32(c+8)))
	base.MemoryFill(m, W, int32(0), b)
	goto t
u:
	X = *(*int32)(unsafe.Add(a, uint32(c+12)))
	base.MemoryFill(m, X, int32(0), b)
	goto v
l:
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	base.MemoryFill(m, Y, int32(0), b)
	goto m
e:
	d = B
	q = g
	F = g
w:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	j = q + f
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ac+ad))))
	G = 4
	af = *(*int32)(unsafe.Add(a, uint32(d+G)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(af+ag))))
	ai = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(ai+aj))))
	al = *(*int32)(unsafe.Add(a, uint32(d+12)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(al+am))))
	r = F + ae + ah + ak + an
	k = q + G
	if e&2147483644 != k {
		d = d + 16
		q = k
		F = r
		goto w
	}
	if C == 0 {
		Q = r
		goto h
	}
	H = k + f
	I = k
	J = r
	goto f
}
func Fn23823(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, ad, b, ae, e, q, G, af, r, H, ag, ah, ai, I, aj, s int32
	var d, ak, al, l, am, t, an, ao, ap, aq, g, u, J, ar, as, at int32
	var au, av, aw, ax, v, c, w, ay, az, aA, aB, aC, aD, aE, aF, x int32
	var K, aG, n, y, aH, L, aI, z, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var A, N, o, O, aR, aS, B, p, P, aT, f, C, D, aU, h, aV int32
	var E, Q, R, S, T, U, aW, aX, V, aY, aZ, a0 int32
	var i, a1, W, X, Y, Z, aa, ab, F, j, ac int64
	_, _, _, _, _, _, _ = ah, ar, at, aw, aE, aQ, aW
	k = 0
	ad = m.G0
	b = ad - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+176)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b + 177
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = k
	ae = m.G0
	e = ae - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if G&17 != 0 {
		r = k
		goto c
	}
	if G&2 != 0 {
		r = q + 6
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)+16))
	r = af
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r + H<<1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = Fn26636(m, b+28, 0, e+12, ag-H)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ai
	m.G0 = e + 16
	I = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	if I&17 != 0 {
		s = 0
		goto d
	}
	if I&2 != 0 {
		s = b + 34
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	s = aj
d:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	d = b + 96
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = ak - al
	am = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	t = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if t == 0 {
		goto l
	}
	if l < -1 {
		goto e
	}
	if 1&base.B2i32(l == -1) != 0 {
		goto e
	}
	if l != -1 {
		g = l
		u = 8
		goto m
	}
	ap = Fn26892(m, t)
	a = m.M
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	g = ap
	u = aq
m:
	if g <= 1023 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	J = u | -32
o:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g + 0
f:
	ar = Fn25403(m, b+168, d, b+164)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn26647(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	aw = Fn26647(m, b+28)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if v == 26 {
		V = 65811
		goto g
	}
	if 0 < v {
		V = v
		goto g
	}
	c = b + 96
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(w)
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(w)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23908372
	ay = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn23568(m, c, b+8, b+28)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 < aB {
		goto h
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if int32(uint32(aC&4)>>2) != 0 {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if int32(uint32(aD&2)>>1) == 0 {
		goto p
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65811
	aE = Fn23530(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
i:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if aY != 0 {
		goto q
	}
j:
	m.G0 = b + 224
	return
l:
	an = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(an)
	goto f
e:
	ao = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ao)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto f
n:
	J = u&31 | g<<5
	goto o
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = V
	goto i
p:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if 0 < K {
		goto r
	}
s:
	o = x
t:
	W = 0
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	B = aR + aS
	p = O + B - 1
	if 0 <= p {
		goto u
	}
	F = W
v:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aV&1 != 0 {
		goto w
	}
	j = F
x:
	if j == 0 {
		goto y
	}
	E = 0
	if base.I32_extend16_s(o) <= E {
		goto z
	}
	Q = E
A:
	if j == 5 {
		goto B
	}
	R = 5
C:
	if j == 1 {
		goto D
	}
	S = R
E:
	T = Q
	ac = j
	U = S
F:
	*(*int64)(unsafe.Add(a, uint32(l1)+20)) = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+18)) = uint16(T)
	*(*uint16)(unsafe.Add(a, uint32(l1)+16)) = uint16(o)
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	aW = Fn23530(m, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto i
r:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	n = 1 - K
	y = aG
G:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aH == 46 {
		goto H
	}
	A = 1
	N = n + A
	if N != A {
		n = N
		y = y + A
		goto G
	}
	goto s
H:
	L = x - n
	aI = m.G0
	z = aI - 16
	m.G0 = z
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aJ == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aL = Fn25721(m, aK, L, b+104)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aN = Fn25721(m, aM, L, b+128)
	a = m.M
	if (aL|aN)&255 != 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = Fn25721(m, aO, aP, z+12)
	a = m.M
k:
	m.G0 = z + 16
	o = n
	goto t
u:
	P = 2
	X = *(*int64)(unsafe.Add(a, uint32(c)+48))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	f = p - B
	Y = W
	C = p<<(uint(P)%32) - B<<(uint(P)%32)
	Z = base.I64_extend_i32_u(p) + 1
I:
	if aT&1 != 0 {
		goto J
	}
	if 15 < uint32(f) {
		h = 0
		goto b
	}
	h = base.I32_wrap_i64(int64(uint64(X)>>(uint(base.I64_extend_i32_u(C))%64))) & 15
b:
	aa = base.I64_extend8_s(base.I64_extend_i32_u(h)) + Y*10
	ab = Z - 1
	if 0 < ab {
		f = f - 1
		Y = aa
		C = C - 4
		Z = ab
		goto I
	}
	F = aa
	goto v
J:
	D = 0
	if f < D {
		h = D
		goto b
	}
	if O <= f {
		h = D
		goto b
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(X)))))
	h = aU
	goto b
w:
	j = 0 - F
	goto x
y:
	T = x
	ac = 65810
	U = 9
	goto F
z:
	Q = E - o
	goto A
B:
	R = 7
	goto C
D:
	S = 6
	goto E
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn25407(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn24411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, b, c, A, i, B, C, f, D, E, F, l, n, o, p, d int32
	var G, H, I, J, K, L, N, O, g, q, P, Q, R, S, T, h int32
	var U, j, V, W, X, e, Y, Z, aa, ab, ac, ad, r, ae, s, t int32
	var af, ag, ah, ai, aj, ak, u, al, v, w, am, an, ao, ap, aq, ar int32
	var x, as, at, au, av, aw, ax int32
	var y, k int64
	_, _, _ = am, ao, av
	z = m.G0
	b = z - 160
	m.G0 = b
	c = Fn23892(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = y
	*(*int32)(unsafe.Add(a, uint32(c))) = 23932984
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = y
	i = Fn25528(m, c+128, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+172)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = k
	C = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+200)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 24307284
	*(*int64)(unsafe.Add(a, uint32(c)+188)) = k
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+184)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+262)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(c)+260)) = uint16(f)
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f < D {
		goto d
	}
	if 4 <= uint32(l1) {
		goto i
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	switch E {
	case 0:
		o = 9355702
		goto e
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	m.G0 = b + 160
	return c
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto d
f:
	d = Fn26784(m, 8769120, p, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < H {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[98])))
	if l3 == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	if J <= 0 {
		goto m
	}
n:
	g = 0
b:
	q = 0
	if l3 == q {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)))
	if P <= 0 {
		goto p
	}
q:
	h = 0
c:
	Fn23204(m, c, g, h)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	j = Fn26786(m, d, 8547375, 0, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < W {
		goto r
	}
s:
	e = Fn26786(m, j, I, 0, l3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < Z {
		goto t
	}
	ab = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+92)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 24307284
	if e == 0 {
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+104))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+108))
	r = base.B2i32(ac < ad-1)
v:
	if r != 0 {
		goto h
	}
w:
	Fn24407(m, c, b+88, 0, b+16, l3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn26767(m, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn26767(m, j)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn26647(m, b+88)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
g:
	Fn26767(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
e:
	p = o
	goto f
j:
	o = i + 19
	goto e
k:
	F = *(*int32)(unsafe.Add(a, uint32(i)+28))
	l = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if l != 0 {
		goto x
	}
	n = 9355702
y:
	p = n
	goto f
x:
	n = l
	goto y
l:
	g = 0
	goto b
m:
	if d == 0 {
		goto z
	}
	switch int32(1) {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto n
z:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	g = 0
	goto b
B:
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	g = O
	goto b
A:
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	g = L
	goto b
o:
	h = 0
	goto c
p:
	if d == 0 {
		goto C
	}
	switch q {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto q
C:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	h = 0
	goto c
E:
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	h = T
	goto c
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	h = R
	goto c
r:
	Fn26767(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto s
t:
	Fn26767(m, j)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto g
u:
	r = 0
	goto v
h:
	ae = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24307284
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = s
	t = Fn26777(m, e, b+156, s, l3)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	ag = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ag <= 0 {
		goto F
	}
	Fn26629(m, b+16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
G:
	u = 0
	al = *(*int32)(unsafe.Add(a, uint32(b)+24))
	v = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if v < u {
		goto H
	}
	w = v >> 5
I:
	am = Fn26686(m, b+88, b+16, u, w)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn26647(m, b+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if e == 0 {
		goto J
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+104))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+108))
	x = base.B2i32(aq < ar-1)
K:
	if x != 0 {
		goto h
	}
	goto w
F:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = t
	ah = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn26639(m, b+16, 1, b+152, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	goto G
H:
	w = al
	goto I
J:
	x = 0
	goto K
}
func Fn24830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, C, g, D, o, E, p, q, e, j, F, k, G, H, I, l int32
	var c, J, K, r, f, L, d, N, s, t, u, O, P, b, Q, R int32
	var v, S, T, U, V, w, W, x, X, h, Y, Z, aa, ab, ac, ad int32
	var ae, af, y, ag, ah, ai, aj, z, ak, al, am, an, ao, ap, A, B int32
	var i int32
	_, _, _, _ = S, ad, ah, am
	n = 0
	C = m.G0
	g = C + -64
	m.G0 = g
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	if n < D {
		i = n
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto h
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	if E == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p <= 0 {
		i = 1
		goto d
	}
	q = p
j:
	e = 0
k:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	if F != 0 {
		goto l
	}
	c = j
m:
	if c == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if J&K == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		goto n
	}
	d = r
o:
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < N {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t != 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = Fn26634(m, g, aj, -1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn24808(m, d, s, l1, z, l3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn26647(m, z)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
q:
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ao {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 <= ap {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
b:
	A = 1
	B = e + A
	if q != B {
		e = B
		goto k
	}
	i = A
d:
	m.G0 = g - -64
	return i
h:
	i = 1
	goto d
i:
	q = 1
	goto j
l:
	k = 0
	if e < k {
		l = k
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if G <= e {
		l = k
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H+e<<2)))
	l = I
f:
	c = l
	goto m
r:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto b
n:
	f = Fn25405(m, 8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if f == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 23939760
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	d = f
	goto o
a:
	return 0
p:
	u = Fn26634(m, g, t, -1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < P {
		goto c
	}
	b = Fn25405(m, 76)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if b != 0 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < W {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
c:
	ah = Fn26647(m, u)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto q
g:
	Fn27005(m, y, b, l3)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
e:
	ad = Fn26647(m, v)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn24872(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
t:
	x = Fn25405(m, 24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if x == 0 {
		goto u
	}
	h = Fn26999(m, x, 16970, 0, l3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	Z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Z <= 0 {
		y = h
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	m.T0[ab].(func(*base.Module, int32))(m, h)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto e
s:
	R = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24307284
	v = b + 4
	S = Fn26641(m, v, u, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < V {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w == 0 {
		goto t
	}
	y = w
	goto g
u:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto e
}
func Fn25096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ap, aq, A, ar, B, C, as, at, D, au, av, aw, n, E, ax, F int32
	var ay, az, aA, o, G, aB, H, p, aC, I, d, aD, J, q, aE, K int32
	var e, r, L, aF, s, N, O, P, t, Q, f, aG, R, S, g, c int32
	var T, u, aH, U, h, aI, V, v, aJ, W, i, w, X, aK, x, Y int32
	var Z, aa, y, ab, j, aL, ac, ad, k, z, aM, ae, af, b, ag, aN int32
	var aO, aP, aQ, ah, ai, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var aj, ak, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, al, am, bd int32
	var be, bf, bg, an, ao, l, bh, bi int32
	_, _ = as, bh
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if ap&1 != 0 {
		goto h
	}
i:
	A = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if B < A {
		goto j
	}
	C = B >> 5
k:
	as = Fn26644(m, l1, A, C, 23943282, 0, 3)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if D&1 != 0 {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = base.I32_extend16_s(D)
	if n < 0 {
		goto m
	}
	E = n >> 5
n:
	if E == 0 {
		goto b
	}
	ax = n & 30
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(ax)
b:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if F&1 != 0 {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	o = base.I32_extend16_s(F)
	if o < 0 {
		goto p
	}
	G = o >> 5
q:
	if G == 0 {
		goto c
	}
	aB = o & 30
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(aB)
c:
	H = 45
	p = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if I < p {
		goto r
	}
	d = I >> 5
s:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if J&2 != 0 {
		goto t
	}
	q = aD
u:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = base.I32_extend16_s(J)
	if K < 0 {
		goto v
	}
	e = K >> 5
w:
	if p < e {
		goto x
	}
	r = e
y:
	L = 0
	aF = m.G0
	s = aF - 16
	m.G0 = s
	*(*uint16)(unsafe.Add(a, uint32(s)+14)) = uint16(H)
	N = e - r
	if d < N {
		goto z
	}
	O = N
A:
	P = 0
	if P <= d {
		goto B
	}
	t = P
C:
	if t <= 0 {
		g = L
		goto d
	}
	Q = t << 1
	f = q + r<<1
D:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if H == aG {
		goto E
	}
	R = 2
	S = Q - R
	if S != 0 {
		Q = S
		f = f + R
		goto D
	}
	g = L
d:
	m.G0 = s + 16
	if g != 0 {
		goto F
	}
	c = -1
G:
	T = 47
	u = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if U < u {
		goto H
	}
	h = U >> 5
I:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if V&2 != 0 {
		goto J
	}
	v = aI
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = base.I32_extend16_s(V)
	if W < 0 {
		goto L
	}
	i = W >> 5
M:
	if u < i {
		goto N
	}
	w = i
O:
	X = 0
	aK = m.G0
	x = aK - 16
	m.G0 = x
	*(*uint16)(unsafe.Add(a, uint32(x)+14)) = uint16(T)
	Y = i - w
	if h < Y {
		goto P
	}
	Z = Y
Q:
	aa = 0
	if aa <= h {
		goto R
	}
	y = aa
S:
	if y <= 0 {
		k = X
		goto e
	}
	ab = y << 1
	j = v + w<<1
T:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if T == aL {
		goto U
	}
	ac = 2
	ad = ab - ac
	if ad != 0 {
		ab = ad
		j = j + ac
		goto T
	}
	k = X
e:
	m.G0 = x + 16
	if k != 0 {
		goto V
	}
	z = -1
W:
	if z < 0 {
		goto X
	}
	b = z
Y:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(ag)
	if c < ag {
		goto Z
	}
	if c < b {
		goto aa
	}
	if 0 < b {
		goto ab
	}
ac:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	m.T0[ba].(func(*base.Module, int32, int32, int32, int32))(m, l0, b, c, l3)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if al < 0 {
		goto ad
	}
	am = al >> 5
ae:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	m.T0[be].(func(*base.Module, int32, int32, int32, int32))(m, l0, c+1, am, l2)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
f:
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	an = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if an < 0 {
		goto af
	}
	ao = an >> 5
ag:
	if 0 < ao {
		goto ah
	}
g:
	return
h:
	aq = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(aq)
	goto i
j:
	C = ar
	goto k
a:
	return
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if au&1 != 0 {
		goto ai
	}
aj:
	goto b
ai:
	av = 2
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(av)
	goto aj
m:
	E = aw
	goto n
o:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if ay&1 != 0 {
		goto ak
	}
al:
	goto c
ak:
	az = 2
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(az)
	goto al
p:
	G = aA
	goto q
r:
	d = aC
	goto s
t:
	q = l0 + 6
	goto u
v:
	e = aE
	goto w
x:
	r = p
	goto y
z:
	O = d
	goto A
B:
	t = O
	goto C
E:
	g = f
	goto d
F:
	c = (g - q) >> 1
	goto G
H:
	h = aH
	goto I
J:
	v = l0 + 6
	goto K
L:
	i = aJ
	goto M
N:
	w = u
	goto O
P:
	Z = h
	goto Q
R:
	y = Z
	goto S
U:
	k = j
	goto e
V:
	z = (k - v) >> 1
	goto W
X:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if ae < 0 {
		goto am
	}
	af = ae >> 5
an:
	b = af
	goto Y
am:
	af = aM
	goto an
Z:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	m.T0[aO].(func(*base.Module, int32, int32, int32, int32))(m, l0, 0, b, l2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if ah < 0 {
		goto ao
	}
	ai = ah >> 5
ap:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	m.T0[aS].(func(*base.Module, int32, int32, int32, int32))(m, l0, b, ai, l3)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto f
ao:
	ai = aQ
	goto ap
aa:
	if c != 0 {
		goto aq
	}
ar:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	m.T0[aZ].(func(*base.Module, int32, int32, int32, int32))(m, l0, c+1, b, l2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aj < 0 {
		goto as
	}
	ak = aj >> 5
at:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	m.T0[a3].(func(*base.Module, int32, int32, int32, int32))(m, l0, b, ak, l3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto f
aq:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	m.T0[aV].(func(*base.Module, int32, int32, int32, int32))(m, l0, 0, c, l1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(aX)
	goto ar
as:
	ak = a1
	goto at
ab:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	m.T0[a6].(func(*base.Module, int32, int32, int32, int32))(m, l0, 0, b, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(a8)
	goto ac
ad:
	am = bc
	goto ae
af:
	ao = bg
	goto ag
ah:
	l = 0
	bh = Fn26644(m, l3, l, 1, l, l, l)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn25287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, j, r, s, t, L, N, O, P, e, d, u, v, w, x int32
	var h, Q, R, y, c, z, S, T, k, U, V, W, X, Y, l, A int32
	var Z, aa, ab, ac, B, ad, ae, af, ag, ah, C, ai, D, aj, E, n int32
	var ak, o, F, G, al, H, am, an, I, ao, ap, aq, ar, as, J, p int32
	var f, g, q, i, at, au, av, aw, ax, ay int32
	_, _, _, _ = Q, af, av, ax
	K = m.G0
	b = K - 144
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if j < r {
		goto f
	}
g:
	m.G0 = b + 144
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	s = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(s)
	t = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+40))
	O = m.T0[N].(func(*base.Module, int32, int32) int32)(m, l1, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = j
	d = r
	u = O
h:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+80)))
	if v&1 != 0 {
		goto i
	}
	w = v & 30
j:
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(w)
	x = e
	h = u
k:
	Q = Fn26658(m, b+76, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if uint32(h) < 65536 {
		goto l
	}
	y = 2
m:
	c = y + x
	if d <= c {
		l = h
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+40))
	k = m.T0[T].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+60))
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, z, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		x = c
		h = k
		goto k
	}
	l = k
n:
	if l3 == 0 {
		goto c
	}
	if c != d {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+64))
	ab = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, A, l)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		q = e
		i = d
		goto d
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32, int32) int32)(m, B, b+76, b+12, b+140)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if 0 < ah {
		goto o
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b)+80)))
	if C&1 != 0 {
		goto p
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if D&1 != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	E = base.I32_extend16_s(C)
	if E < 0 {
		goto q
	}
	n = E >> 5
r:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = base.I32_extend16_s(D)
	if o < 0 {
		goto s
	}
	F = o >> 5
t:
	if n != F {
		goto b
	}
	G = b + 76
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if o&2 != 0 {
		goto u
	}
	H = al
v:
	am = *(*int32)(unsafe.Add(a, uint32(G)+16))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(G)+4)))
	if an&2 != 0 {
		goto w
	}
	I = am
x:
	ao = Fn27942(m, I, H, n<<1)
	a = m.M
	if base.B2i32(ao == 0) == 0 {
		goto b
	}
	f = d
	g = c
e:
	if g < f {
		e = g
		d = f
		u = l
		goto h
	}
	q = g
	i = f
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = q
	at = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = i
	au = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = au + (i - at)
	av = Fn26647(m, b+12)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn26647(m, b+76)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		goto g
	}
a:
	return
i:
	w = 2
	goto j
l:
	y = 1
	goto m
o:
	q = c
	i = d
	goto d
b:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	m.T0[aq].(func(*base.Module, int32, int32, int32, int32))(m, l1, e, c, b+12)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	if J < 0 {
		goto y
	}
	p = J >> 5
z:
	f = e + d - c + p
	g = p + e
	goto e
p:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if ai&1 == 0 {
		goto b
	}
	f = d
	g = c
	goto e
q:
	n = aj
	goto r
s:
	F = ak
	goto t
u:
	H = b + 18
	goto v
w:
	I = b + 82
	goto x
y:
	p = as
	goto z
}
func Fn26370(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, a, k, g, h, c, l, e, d, i int32
	var n, j, o float32
	if l1 < 8 {
		a = 0
		goto a
	}
	if uint32(l1) < 14 {
		a = 1
		goto a
	}
	if uint32(l1) < 32 {
		a = 2
		goto a
	}
	if uint32(l1) < 62 {
		a = 3
		goto a
	}
	if uint32(l1) < 128 {
		a = 4
		goto a
	}
	if uint32(l1) < 252 {
		a = 5
		goto a
	}
	if uint32(l1) < 510 {
		a = 6
		goto a
	}
	if uint32(l1) < 1022 {
		a = 7
		goto a
	}
	if uint32(l1) < 2040 {
		a = 8
		goto a
	}
	if uint32(l1) < 4094 {
		a = 9
		goto a
	}
	if uint32(l1) < 8192 {
		a = 10
		goto a
	}
	if uint32(l1) < 16382 {
		a = 11
		goto a
	}
	if uint32(l1) < 32750 {
		a = 12
		goto a
	}
	if uint32(l1) < 65522 {
		a = 13
		goto a
	}
	if uint32(l1) < 131072 {
		a = 14
		goto a
	}
	if uint32(l1) < 262140 {
		a = 15
		goto a
	}
	if uint32(l1) < 524288 {
		a = 16
		goto a
	}
	if uint32(l1) < 1048574 {
		a = 17
		goto a
	}
	if uint32(l1) < 2097144 {
		a = 18
		goto a
	}
	if uint32(l1) < 4194302 {
		a = 19
		goto a
	}
	if uint32(l1) < 8388594 {
		a = 20
		goto a
	}
	if uint32(l1) < 16777214 {
		a = 21
		goto a
	}
	if uint32(l1) < 33554394 {
		a = 22
		goto a
	}
	if uint32(l1) < 67108860 {
		a = 23
		goto a
	}
	if uint32(l1) < 134217690 {
		a = 24
		goto a
	}
	if uint32(l1) < 268435400 {
		a = 25
		goto a
	}
	if uint32(l1) < 536870910 {
		a = 26
		goto a
	}
	if 1073741789 < uint32(l1) {
		goto c
	}
	f = 27
d:
	a = f
a:
	k = *(*int32)(unsafe.Add(b, uint32(l2)))
	if k <= 0 {
		goto e
	}
f:
	return
c:
	f = 28
	goto d
e:
	g = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+49)) = uint8(g)
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 15795
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 15794
	*(*uint8)(unsafe.Add(b, uint32(l0)+48)) = uint8(a)
	*(*int64)(unsafe.Add(b, uint32(l0)+40)) = 1056964608
	h = *(*int32)(unsafe.Add(b, uint32(a<<2)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = h
	c = Fn25405(m, h*12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	if c == 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 0 < e {
		goto i
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = 0
	n = *(*float32)(unsafe.Add(b, uint32(l0)+44))
	j = base.F32_convert_i32_s(e)
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = base.I32_trunc_sat_f32_s(base.F32_mul(n, j))
	o = *(*float32)(unsafe.Add(b, uint32(l0)+40))
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(o, j))
	goto f
g:
	return
h:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 7
	return
i:
	d = c
j:
	*(*int64)(unsafe.Add(b, uint32(d))) = 2147483649
	*(*int32)(unsafe.Add(b, uint32(d+8))) = 0
	i = d + 12
	if uint32(i) < uint32(c+e*12) {
		d = i
		goto j
	}
	goto b
	goto b
}
func Fn26949(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var p, q, r, c, g, d, h, s, b, z int64
	var e, t, A, B, l, i, f, n, j, C, u, D, E, F, v, k int32
	var w, G, H, x, I, J, o, y int32
	p = 0
	if l1 < p {
		b = p
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	q = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if l1 < q {
		goto e
	}
	r = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if 0 <= r {
		b = r
		goto a
	}
	l = base.I32_wrap_i64(l1)
	if 2147483615 < uint64(l1) {
		goto f
	}
	i = l + 32
g:
	f = base.I32_wrap_i64(q)
	if f < i {
		goto h
	}
	k = f
i:
	if l1 == 0 {
		d = l1
		goto c
	}
	w = e + l<<1
	G = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if G&-1024 != 56320 {
		d = l1
		goto c
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(w-2))))
	d = l1 - base.I64_extend_i32_u(base.B2i32(H&64512 == 55296))
c:
	if k == 2147483647 {
		goto j
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(e+k<<1-2))))
	o = k - base.B2i32(J&64512 == 55296)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_s(o)
	b = d
a:
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(b)
	if l2 != 0 {
		goto k
	}
d:
	y = base.B2i32(l2 == 0) & base.B2i32(0 < b)
l:
	return y
e:
	if l1 == 0 {
		goto m
	}
	t = e + base.I32_wrap_i64(l1)<<1
	A = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if A&-1024 != 56320 {
		goto n
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(t-2))))
	b = l1 - base.I64_extend_i32_u(base.B2i32(B&64512 == 55296))
	goto a
m:
	b = l1
	goto a
n:
	b = l1
	goto a
f:
	i = 2147483647
	goto g
h:
	n = e + f<<1
	j = f
	c = base.I64_extend_i32_s(f)
o:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if C == 0 {
		goto p
	}
	v = j + 1
	if i != v {
		n = n + 2
		j = v
		c = c + 1
		goto o
	}
	k = i
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	if c <= l1 {
		g = c
		goto b
	}
	if l1 == 0 {
		g = l1
		goto b
	}
	u = e + l<<1
	D = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if D&-1024 != 56320 {
		g = l1
		goto b
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(u-2))))
	g = l1 - base.I64_extend_i32_u(base.B2i32(E&64512 == 55296))
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F & -3
	b = g
	goto a
j:
	x = 2147483647
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = x
	h = 2147483647
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I & -3
	if h <= d {
		goto q
	}
	s = d
r:
	b = s
	goto a
q:
	s = h
	goto r
k:
	z = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if b < z {
		y = 1
		goto l
	}
	goto d
	goto d
}
func Fn27843(m *base.Module, l0 float64) float64 {
	a := m.M
	var d, i, j int64
	var b, l, e, n, o, p, f, g, x, y, z, A, B, C, D, E float64
	var F, G, q, r, H, I, s, J, K, L, c, t, k, N, O, P float64
	var Q, R, S, u float64
	var v, w, h int32
	d = base.I64_reinterpret_f64(l0)
	if uint64(d-4606619468846596096) <= 854320534781951 {
		goto a
	}
	v = base.I32_wrap_i64(int64(uint64(d) >> 48))
	if uint32(v-32752) <= 4294934559 {
		goto b
	}
	i = d
c:
	j = i - 4604367669032910848
	r = base.F64_convert_i64_s(j >> 52)
	H = *(*float64)(unsafe.Add(a, _consts[111]))
	h = base.I32_wrap_i64(int64(uint64(j)>>45)) & 127 << 4
	I = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	s = base.F64_add(base.F64_mul(r, H), I)
	J = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	K = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	L = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
	c = base.F64_mul(J, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(i-j&-4503599627370496), K), L))
	t = base.F64_add(s, c)
	k = base.F64_mul(c, c)
	N = *(*float64)(unsafe.Add(a, _consts[116]))
	O = *(*float64)(unsafe.Add(a, _consts[117]))
	P = *(*float64)(unsafe.Add(a, _consts[118]))
	Q = *(*float64)(unsafe.Add(a, _consts[119]))
	R = *(*float64)(unsafe.Add(a, _consts[120]))
	S = *(*float64)(unsafe.Add(a, _consts[121]))
	u = base.F64_add(t, base.F64_add(base.F64_mul(base.F64_mul(c, k), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(c, N), O)), base.F64_add(base.F64_mul(c, P), Q))), base.F64_add(base.F64_mul(k, R), base.F64_add(base.F64_mul(r, S), base.F64_add(c, base.F64_sub(s, t))))))
d:
	return u
a:
	b = base.F64_add(l0, float64(-1))
	l = base.F64_mul(b, float64(1.34217728e+08))
	e = base.F64_sub(base.F64_add(b, l), l)
	n = *(*float64)(unsafe.Add(a, _consts[100]))
	o = base.F64_mul(base.F64_mul(e, e), n)
	p = base.F64_add(b, o)
	f = base.F64_mul(b, b)
	g = base.F64_mul(b, f)
	x = *(*float64)(unsafe.Add(a, _consts[101]))
	y = *(*float64)(unsafe.Add(a, _consts[102]))
	z = *(*float64)(unsafe.Add(a, _consts[103]))
	A = *(*float64)(unsafe.Add(a, _consts[104]))
	B = *(*float64)(unsafe.Add(a, _consts[105]))
	C = *(*float64)(unsafe.Add(a, _consts[106]))
	D = *(*float64)(unsafe.Add(a, _consts[107]))
	E = *(*float64)(unsafe.Add(a, _consts[108]))
	F = *(*float64)(unsafe.Add(a, _consts[109]))
	G = *(*float64)(unsafe.Add(a, _consts[110]))
	return base.F64_add(p, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, x), base.F64_add(base.F64_mul(f, y), base.F64_add(base.F64_mul(b, z), A)))), base.F64_add(base.F64_mul(f, B), base.F64_add(base.F64_mul(b, C), D)))), base.F64_add(base.F64_mul(f, E), base.F64_add(base.F64_mul(b, F), G)))), base.F64_add(base.F64_mul(base.F64_mul(base.F64_sub(b, e), n), base.F64_add(b, e)), base.F64_add(o, base.F64_sub(b, p)))))
b:
	if base.F64_eq(l0, float64(0)) != 0 {
		goto e
	}
	if d == 9218868437227405312 {
		u = l0
		goto d
	}
	w = 32752
	if base.B2i32(v&w != w)&base.B2i32(0 <= d) == 0 {
		goto f
	}
	i = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15))) - 234187180623265792
	goto c
e:
	return math.Float64frombits(uint64(0xfff0000000000000))
f:
	q = base.F64_sub(l0, l0)
	return base.F64_div(q, q)
}
