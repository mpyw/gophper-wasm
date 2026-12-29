//go:build !arm64 && !amd64

package p138

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p137"
	"unsafe"
)

func Fn481(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, b, v, w, x, y, z, A, B, C, D, E, F, k, i int32
	var G, l, H, n, d, I, J, K, L, N, O, P, o, Q, R, S int32
	var T, p, U, q, r, V, e, s, W, f, X, Y, t, Z, j, aa int32
	var ab, u, ac, g, ad int32
	h = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+-48))) = c + -4
	*(*int32)(unsafe.Add(a, uint32(c+-44))) = c + -8
	*(*int32)(unsafe.Add(a, uint32(c+-40))) = c + -28
	*(*int32)(unsafe.Add(a, uint32(c+-36))) = c + -32
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + -20
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -24
	w = Fn9565(m, v, 8496123, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if y < 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if A < 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C <= 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+36))
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if F != 0 {
		goto g
	}
	k = 9203405
h:
	i = Fn544(m, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if i == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = Fn9490(m, n&-8+24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	K = *(*int32)(unsafe.Add(a, uint32(b)+48))
	L = *(*int32)(unsafe.Add(a, uint32(b)+44))
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	o = d + 16
	Q = Fn15580(m, J, K, L, N, O, i, P, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 1 {
		goto j
	}
	p = Fn15016(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if p != 0 {
		goto k
	}
l:
	j = 2
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aa&64 != 0 {
		g = j
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	u = ab - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		g = j
		goto c
	}
	Fn9443(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = j
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	Fn546(m, i)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
d:
	Fn9538(m, 1, 8751142, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
e:
	Fn9538(m, 2, 8750926, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
f:
	Fn9538(m, 3, 9213396, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
g:
	k = E
	goto h
i:
	l = 0
	Fn8929(m, l, 2, 8696781, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(o+S))) = uint8(T)
	g = 262
	goto c
k:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if q == 0 {
		goto m
	}
	e = q
n:
	s = p
o:
	W = *(*int32)(unsafe.Add(a, uint32(e)+64))
	f = base.I32_rem_s(W+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = f
	X = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if X == f {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(e+f<<2))) = s
	t = Fn15016(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if t != 0 {
		s = t
		goto o
	}
	goto l
m:
	r = Fn9519(m, 1, 72)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	e = r
	goto n
p:
	Y = base.I32_rem_s(base.I32_extend8_s(f+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = Y
	goto q
}
func Fn713(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, r, b, e, s, t, u, v, w, x, j, y, z, A, B, c int32
	var C, D, E, F, G, k, H, I, f, J, K, L, l, N, n, o int32
	var g, O, h, P, p, Q, R, S, T int32
	var d, q, U int64
	i = 0
	d = 0
	r = m.G0
	b = r - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 108
	t = Fn9565(m, s, 8709983, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e-72))))
	if w == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if A == 0 {
		goto e
	}
	c = Fn9498(m, 1, 76)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e - 36
	D = *(*int32)(unsafe.Add(a, uint32(e-68)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = 0
	H = Fn20162(m, D, E+16, F, G|1, c, 364, k, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto f
	}
	Fn9443(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn9628(m, b+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 112
	return
a:
	return
c:
	Fn9628(m, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
d:
	Fn9628(m, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	Fn11878(m, j, 8916504, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
e:
	Fn9628(m, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+108))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if J&64 == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = U
	L = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	if base.I32_wrap_i64(q) == 25639048 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if g != 0 {
		goto k
	}
l:
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if h != 0 {
		goto m
	}
n:
	p = e + -64
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
g:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = K + 1
	goto h
i:
	l = Fn9474(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = c + 12
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	base.MemoryCopy(m, l, o, int32(156))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	goto j
k:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
	goto l
m:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
	goto n
}
func Fn769(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, A, B, C, D, E, l, F, G, H, I, J, K, L, n, b int32
	var o, p, N, c, O, P, Q, q, R, e, r, S, T, U, f, V int32
	var g, s, W, X, t, Y, Z, aa, u, v, w, x, y, ab, ac, ad int32
	var ae, d, z, af, ag, h, ah, ai, aj, ak, i, al, am, an, j, ao int32
	var ap int32
	_, _, _, _, _ = F, P, ad, am, ao
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k&1 != 0 {
		goto d
	}
	l = k
e:
	if l&2 != 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto g
	}
	g = 23
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = g
	s = Fn9490(m, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = X | 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = s
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = t
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa
	u = 4
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v&u != 0 {
		goto i
	}
	w = 2
j:
	x = v & 8
	if x != 0 {
		goto k
	}
	y = w
l:
	ab = Fn13348(m, l0, y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	switch ab {
	case 0:
		goto m
	case 1:
		goto c
	default:
	}
	ao = Fn13345(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	return -1
b:
	return j
d:
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = Fn13344(m, l0, A, 8, B, 9, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = E
	goto e
a:
	return 0
n:
	return -1
f:
	F = Fn13345(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if H&8 != 0 {
		j = 0
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	K = Fn13344(m, l0, I, 8, J, 9, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		n = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = n
		return n
	}
	return -1
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if uint32(p) < uint32(b) {
		goto o
	}
	e = b
	r = o
p:
	if e != 0 {
		goto q
	}
r:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = U - f
	V = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f + V
	g = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(f), float64(1.015))) + 23
	goto h
o:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	c = Fn9491(m, o, N+(b+p))
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
		q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		R = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = q + R
		e = q
		r = c
		goto p
	}
	P = Fn13345(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return -1
q:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, r+S, T, e)
	goto r
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		goto s
	}
	h = t
t:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = h
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = ai + (ah - h)
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = aj - ak
	i = 0
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if al&8 == i {
		j = i
		goto b
	}
	am = Fn13345(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	j = i
	goto b
m:
	if x == 0 {
		goto c
	}
	ad = Fn13345(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	return -1
i:
	w = 3
	goto j
k:
	y = u
	goto l
s:
	if d != 0 {
		goto u
	}
v:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = ag
	goto t
u:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	base.MemoryCopy(m, z, z+af-d, d)
	goto v
}
func Fn1765(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2848(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, N, s, O, t, P, k, Q, R, u, v, S, w, x, y, z int32
	var T, d, f, e, U, l, V, A, W, B, C, X, n, o, c, p int32
	var Y, q, Z, aa, g, ab, r, ac, b, ad, D, ae, af, E, F, G int32
	var H, ag, h, I, ah, J, ai, aj, i, ak, K, al, L int32
	j = 0
	Fn2376(m, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if O != s {
		goto g
	}
	k = l0 + 48
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Q == 6 {
		goto h
	}
	u = 1
	v = Fn9547(m, k, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if v != 0 {
		d = v
		goto d
	}
	w = k
	x = 9
	y = u
	z = 4
i:
	Fn9530(m, x, y, 0, z, w)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		return
	}
a:
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = f - 16
	Fn2376(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = f - 8
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if V == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B < 0 {
		goto k
	}
	n = 0
	o = d + 16
	c = f - 12
	Fn26977(m, n, n, n, o, B, -1, c)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p <= 0 {
		goto e
	}
	if p == 15 {
		goto e
	}
	Fn2382(m, e, p, 9174541)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
g:
	t = 1
	Fn9529(m, t, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	w = j
	x = s
	y = j
	z = 0
	goto i
h:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	d = R
	goto d
j:
	A = 0
	Fn11878(m, A, 8605265, A)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	K = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	*(*uint8)(unsafe.Add(a, uint32(H+E))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if al&64 != 0 {
		goto m
	}
	L = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	return
k:
	C = 15
	*(*int32)(unsafe.Add(a, uint32(f-12))) = C
	Fn2382(m, e, C, 9174541)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
e:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = Fn25098(m, Z, o, aa, q, q, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r <= 0 {
		goto f
	}
	if r == 15 {
		goto f
	}
	Fn2382(m, e, r, 8643501)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
f:
	b = Fn9490(m, g&-8+24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = b + 16
	F = g + 1
	if F < g {
		goto o
	}
	G = F
p:
	H = Fn25098(m, ae, o, af, E, G, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h <= 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if I&64 != 0 {
		i = h
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	J = ah - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		i = h
		goto c
	}
	if I&128 != 0 {
		goto q
	}
	Fn9443(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	i = aj
c:
	Fn2382(m, e, i, 8643501)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
o:
	G = 2147483647
	goto p
q:
	Fn28045(m, b)
	a = m.M
	i = h
	goto c
m:
	L = 6
	goto n
}
func Fn4274(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, d, J, K, L int32
	var e, b, N, O, P, Q, R, S, T, U, V, W, f, X, g, Y int32
	var Z int32
	var aa float64
	_, _, _, _, _, _, _, _, _, _, _, _ = i, l, o, q, s, u, w, y, D, J, R, T
	c = 0
	h = 1
	*(*uint8)(unsafe.Add(a, _consts[3])) = uint8(h)
	i = 25636252
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = c
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = 25636204
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, _consts[6])) = 0
	o = 25636240
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = 3195
	q = 25636236
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, _consts[8])) = 3196
	s = 25636232
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = 3197
	u = 25636224
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = c
	w = 25636216
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = 3198
	y = 25636212
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = 3199
	A = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[14])) = A
	B = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[16])) = B
	C = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[18])) = C
	D = 25638316
	E = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = 0
	F = Fn8935(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	*(*uint8)(unsafe.Add(a, _consts[20])) = uint8(H)
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(I)+240)) = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = E
	if F == 0 {
		goto b
	}
	Fn4233(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = -1
c:
	*(*int32)(unsafe.Add(a, _consts[4])) = j
	*(*int32)(unsafe.Add(a, _consts[5])) = k
	*(*int32)(unsafe.Add(a, _consts[6])) = n
	*(*int32)(unsafe.Add(a, _consts[7])) = p
	*(*int32)(unsafe.Add(a, _consts[8])) = r
	*(*int32)(unsafe.Add(a, _consts[9])) = t
	*(*int32)(unsafe.Add(a, _consts[10])) = v
	*(*int32)(unsafe.Add(a, _consts[11])) = x
	*(*int32)(unsafe.Add(a, _consts[12])) = z
	Y = 0
	*(*uint8)(unsafe.Add(a, _consts[3])) = uint8(Y)
	Fn9097(m)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		return g
	}
a:
	return 0
b:
	d = 1
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(d)
	*(*uint8)(unsafe.Add(a, _consts[23])) = uint8(d)
	J = 25635920
	K = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = K&-16 | 0
	*(*int32)(unsafe.Add(a, _consts[25])) = 0
	aa = Fn9109(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[26])) = 0
	e = 1
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(e)
	*(*uint8)(unsafe.Add(a, _consts[28])) = uint8(e)
	*(*int64)(unsafe.Add(a, _consts[29])) = base.I64_trunc_sat_f64_s(aa)
	b = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = b
	*(*int32)(unsafe.Add(a, _consts[31])) = b
	*(*int32)(unsafe.Add(a, _consts[32])) = b
	N = *(*int32)(unsafe.Add(a, _consts[33]))
	O = Fn4281(m, N, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[34]))
	R = Fn27955(m, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 25635484
	U = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	V = 0
	*(*uint8)(unsafe.Add(a, _consts[35])) = uint8(V)
	Fn8936(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[36])) = 0
	*(*uint8)(unsafe.Add(a, _consts[35])) = uint8(U)
	if O != 0 {
		goto d
	}
	f = 0
e:
	g = f
	goto c
d:
	f = -1
	goto e
}
func Fn4368(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, z, b, e, A, h, B, C, o, D, E, i, F, G, p, H int32
	var I, j, J, K, q, L, N, k, l, r, s, t, u, O, d, n int32
	var P, Q, R, S, f, T, U, V, W, X, Y, g, v, w, Z, aa int32
	var ab, ac, ad, ae, x, af, y, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar int32
	c = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4 <= uint32(e) {
		goto g
	}
	if e == 0 {
		goto c
	}
	h = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 4 {
		goto h
	}
	o = 1
	D = Fn9553(m, h, b+12, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		k = h
		l = o
		goto d
	}
i:
	if e == 1 {
		goto c
	}
	i = l0 - -64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F == 4 {
		goto j
	}
	p = 2
	H = Fn9553(m, i, b+8, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		k = i
		l = p
		goto d
	}
k:
	if e != 3 {
		goto c
	}
	j = l0 + 80
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if J == 4 {
		goto l
	}
	q = 3
	L = Fn9553(m, j, b+4, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto c
	}
	k = j
	l = q
d:
	r = k
	s = l
	t = 9
m:
	u = 0
	Fn9530(m, t, s, u, u, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = d - 24
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if P == 0 {
		goto n
	}
	f = d - 80
	T = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	U = int32(*(*uint16)(unsafe.Add(a, _consts[38])))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(d-52)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = Fn4369(m, V, W, 1, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto b
	}
	g = d - 88
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v&15 == 12 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = Fn4371(m, g, l1, v, al, am, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto b
	}
	ap = Fn28015(m, f, 9211274)
	a = m.M
	if ap != 0 {
		goto p
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	Fn9529(m, 0, 3)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		r = c
		s = c
		t = 1
		goto m
	}
a:
	return
h:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	goto i
j:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	goto k
l:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	goto c
n:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 16
	Fn11878(m, 0, 8895041, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
o:
	w = Fn11261(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = Fn4370(m, g, aa, ab, w)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ae == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	y = af - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11804(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
f:
	ai = Fn28015(m, f, 9211274)
	a = m.M
	if ai != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn4332(m, aj, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto r
p:
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn4332(m, aq, g)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4378(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, A, b, i, j, B, d, k, C, l, D, E, F, f, G, H int32
	var n, I, J, o, p, q, r, s, t, u, K, e, L, N, O, P int32
	var Q, v, R, S, w, T, U, x, y, z, V, g, W, X, Y, Z int32
	var aa, ab int32
	var c int64
	h = 0
	A = m.G0
	b = A - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if i&-2 != j {
		goto f
	}
	d = l0 + 48
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if k != 6 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
d:
	if i == 2 {
		goto c
	}
	f = l0 + 80
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if G == 4 {
		goto h
	}
	n = 3
	I = Fn9553(m, f, b+12, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto c
	}
	o = f
	p = n
	q = 9
i:
	r = q
	s = o
	t = p
	u = 0
j:
	Fn9530(m, r, t, 0, u, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(e-24)))
	if L == 0 {
		goto k
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e-74))))
	if Q&16 != 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w != 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if x <= 0 {
		goto n
	}
	y = x - 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	V = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if z&65280 != 0 {
		goto p
	}
q:
	X = Fn4365(m, b+16, e-88, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
f:
	Fn9529(m, 2, 3)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		o = h
		p = h
		q = 1
		goto i
	}
a:
	return
g:
	if k == 4 {
		goto s
	}
	l = 1
	D = Fn9560(m, d, b+52, b+48, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto d
	}
	r = 9
	s = d
	t = l
	u = 28
	goto j
s:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	goto d
h:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	goto c
k:
	N = *(*int32)(unsafe.Add(a, uint32(e)+16))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 16
	Fn11878(m, 0, 8895041, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
l:
	v = 0
	Fn11878(m, v, 8760074, v)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
n:
	Fn9538(m, 1, 9207156, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
m:
	T = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if T != 0 {
		y = -1
		goto o
	}
	Fn9543(m, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
p:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
	goto q
r:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if Z != 0 {
		goto t
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
t:
	Fn11805(m, b+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4983(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, aB, b, r, aC, s, P, Q, aD, aE, aF, j, t, aG, R, S int32
	var aH, aI, u, v, w, x, aJ, aK, T, aL, aM, U, y, z, g, A int32
	var h, B, C, D, E, F, G, H, I, V, W, X, Y, Z, aN, c int32
	var aa, aO, k, ab, e, ac, ad, aP, ae, J, af, ag, l, ah, ai, aQ int32
	var n, aj, ak, aR, al, am, aS, K, an, d, L, aT, ao, ap, o, aU int32
	var aq, ar, f, as, N, aV, at, p, au, av, O, aw, ax, aW, q, ay int32
	var az, aX, aA, aY, aZ int32
	i = 0
	aB = m.G0
	b = aB - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(r) {
		goto j
	}
	if r == 0 {
		goto k
	}
	s = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P != 4 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	j = 0
c:
	if r != 2 {
		goto d
	}
	t = l0 - -64
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aG == 4 {
		goto m
	}
	S = 2
	aH = Fn9553(m, t, b+8, S)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto n
	}
	u = 0
	v = t
	w = S
	x = 9
e:
	Fn9530(m, x, w, 0, u, v)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
o:
	m.G0 = b + 16
	return
f:
	aZ = 1
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(aZ)
	goto o
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[40])) = U
	z = U
	A = 4
	B = 25547804
	D = 1
	y = z
	g = A
	h = B
	C = D
p:
	E = 30
	F = 1812433253
	G = g + (int32(uint32(y)>>(uint(E)%32))^y)*F - 3
	*(*int32)(unsafe.Add(a, uint32(h-12))) = G
	H = g + (int32(uint32(G)>>(uint(E)%32))^G)*F - 2
	*(*int32)(unsafe.Add(a, uint32(h-8))) = H
	I = g + (int32(uint32(H)>>(uint(E)%32))^H)*F - 1
	*(*int32)(unsafe.Add(a, uint32(h-4))) = I
	if g != 624 {
		goto q
	}
	X = 25547780
	*(*int32)(unsafe.Add(a, _consts[41])) = 624
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[40]))
	aN = *(*int32)(unsafe.Add(a, _consts[42]))
	if aN != 0 {
		goto r
	}
	c = Y
	aa = Z
s:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = aO ^ int32(uint32(k&2147483646|aa&-2147483648)>>(uint(ab)%32)) ^ (0-k&ab)&-1727483681
	if c == 904 {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = aS ^ int32(uint32(K&2147483646|k&-2147483648)>>(uint(an)%32)) ^ (0-K&an)&-1727483681
	c = c + 8
	aa = K
	goto s
b:
	Fn4948(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto f
u:
	*(*int32)(unsafe.Add(a, _consts[42])) = 1
	Fn11872(m, 8192, 8913834, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, _consts[42])) = 0
	if j != 0 {
		goto b
	}
	goto g
h:
	if T == 1 {
		goto u
	}
	goto d
n:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	T = aK
	goto h
j:
	Fn9529(m, 0, 2)
	a = m.M
	aC = m.ExcPending
	if aC == 0 {
		u = 0
		v = i
		w = i
		x = 1
		goto e
	}
a:
	return
k:
	*(*int32)(unsafe.Add(a, _consts[42])) = 0
	goto b
v:
	aE = Fn9553(m, s, b+12, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto w
	}
	j = 0
	goto c
l:
	Q = 1
	if P != Q {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	j = 1
	goto c
w:
	u = 1
	v = s
	w = Q
	x = 9
	goto e
m:
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	T = R
	goto h
q:
	V = (int32(uint32(I)>>30) ^ I) * 1812433253
	*(*int32)(unsafe.Add(a, uint32(h))) = g + V
	W = 4
	z = V + (C + 3)
	A = g + W
	B = h + 16
	D = C + W
	y = z
	g = A
	h = B
	C = D
	goto p
i:
	*(*int32)(unsafe.Add(a, _consts[41])) = 0
	goto f
r:
	d = Y
	L = Z
x:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	ao = 0
	ap = 1
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40]))) = aT ^ (ao-L&ap)&-1727483681 ^ int32(uint32(o&2147483646|L&-2147483648)>>(uint(ap)%32))
	if base.B2i32(d == 904) == ao {
		goto y
	}
	f = X + d - 896
	as = -396
	N = o
z:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	at = 0
	p = 1
	au = -1727483681
	av = f + 912
	O = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = 2147483646
	ax = -2147483648
	*(*int32)(unsafe.Add(a, uint32(f+908))) = aV ^ (at-N&p)&au ^ int32(uint32(O&aw|N&ax)>>(uint(p)%32))
	aW = *(*int32)(unsafe.Add(a, uint32(f+4)))
	q = *(*int32)(unsafe.Add(a, uint32(f+916)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aW ^ (at-O&p)&au ^ int32(uint32(q&aw|O&ax)>>(uint(p)%32))
	ay = f + 8
	az = as + 2
	if az != 0 {
		f = ay
		as = az
		N = q
		goto z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = 1
	aY = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(f+916))) = aX ^ (0-q&aA)&-1727483681 ^ int32(uint32(aY&2147483646|q&-2147483648)>>(uint(aA)%32))
	goto i
t:
	e = X + c - 896
	ac = -396
	ad = k
A:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = e + 912
	J = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = 2147483646
	ag = -2147483648
	l = 1
	ah = 0
	ai = -1727483681
	*(*int32)(unsafe.Add(a, uint32(e+908))) = aP ^ int32(uint32(J&af|ad&ag)>>(uint(l)%32)) ^ (ah-J&l)&ai
	aQ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	n = *(*int32)(unsafe.Add(a, uint32(e+916)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aQ ^ int32(uint32(n&af|J&ag)>>(uint(l)%32)) ^ (ah-n&l)&ai
	aj = e + 8
	ak = ac + 2
	if ak != 0 {
		e = aj
		ac = ak
		ad = n
		goto A
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, _consts[40]))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(e+916))) = aR ^ int32(uint32(al&2147483646|n&-2147483648)>>(uint(am)%32)) ^ (0-al&am)&-1727483681
	goto i
y:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	aq = 1
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44]))) = aU ^ (0-o&aq)&-1727483681 ^ int32(uint32(ar&2147483646|o&-2147483648)>>(uint(aq)%32))
	d = d + 8
	L = ar
	goto x
}
func Fn5024(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5367(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5025(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5026(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5366(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5354(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5495(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5043(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5356(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5046(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5357(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5065(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5364(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5470(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5066(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5315(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5068(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5072(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5375(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5376(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5088(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5345(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5091(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5544(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5117(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5421(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5124(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5324(m, l0, 9132218, c, c+4)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5491(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5125(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5324(m, l0, 9083327, c, c+4)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5491(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5139(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5355(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5495(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5160(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5383(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5165(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5337(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5176(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5379(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5177(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5380(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5544(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5181(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5385(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5186(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5187(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5358(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5399(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5491(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5203(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5218(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5334(m, l0, 9100606, c, c+4)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5491(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5219(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5334(m, l0, 9100751, c, c+4)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5491(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5235(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5365(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5491(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5265(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5404(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5544(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5369(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5272(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5372(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5491(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5388(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5389(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5396(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5425(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5290(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5428(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5535(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3865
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5292(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5409(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5459(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3827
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5295(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5431(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5297(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5413(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5298(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5405(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5470(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5300(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5415(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5530(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5347(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5302(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5417(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5470(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5303(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5418(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3869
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5305(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5406(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5560(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3870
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5307(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5410(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3872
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5308(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5412(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3872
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5310(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5419(m, l0, b, c, c+4, 0)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5856(m *base.Module, l0 int32, l1 int32) {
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
	Fn9530(m, q, s, t, t, r)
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
	l = Fn5842(m, e, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l < 0 {
		goto k
	}
	Fn5445(m, b, g, 9068985, 4)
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
	W = Fn5914(m, e, l, S, T, A)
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
	d = Fn9464(m)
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
	Fn9443(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
f:
	n = 1
	Fn9529(m, n, -1)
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
	N = Fn11655(m, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
e:
	Fn5484(m, b, c)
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
	Fn9443(m, c)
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
	Fn28045(m, c)
	a = m.M
	goto c
n:
	A = 43
	goto o
p:
	Y = *(*int32)(unsafe.Add(a, _consts[48]))
	Z = Fn9987(m, Y, 8852274, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	Fn5966(m, l0, l1, e, 0)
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
func Fn5928(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, aa, b, e, ab, x, c, d, y, z, l, n, o, p, A, B int32
	var C, h, i, ac, ad, D, E, ae, F, q, af, ag, j, ah, G, k int32
	var f, r, H, I, J, ai, K, L, N, O, P, s, Q, R, S, T int32
	var aj, U, t, V, u, ak, W, g, al, v, am, an, ao, ap, aq, ar int32
	var X, as, at, au, av, aw, Y, ax int32
	var ay, Z int64
	var az, aA float64
	_, _ = ac, av
	w = 0
	aa = m.G0
	b = aa - 1056
	m.G0 = b
	e = Fn9498(m, l2, 4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if l2 != 0 {
		goto d
	}
e:
	Fn9443(m, e)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		m.G0 = b + 1056
		return
	}
a:
	return
d:
	x = l2 & 7
	if 8 <= uint32(l2) {
		goto f
	}
	n = w
g:
	o = n
	p = e + n<<2
	A = x
h:
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	B = 1
	C = A - B
	if C != 0 {
		o = o + B
		p = p + 4
		A = C
		goto h
	}
i:
	if 2 <= l2 {
		goto j
	}
k:
	F = l2
	q = e
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	ag = *(*int32)(unsafe.Add(a, uint32(l1+af<<2)))
	j = ag + 16
	ah = Fn28022(m, j)
	a = m.M
	G = Fn28010(m, j, 58, ah+1)
	a = m.M
	k = G + 1
b:
	f = k + 1
	r = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	H = r & 255
	if H == 32 {
		k = f
		goto b
	}
	if 4294967290 < uint32(r-14) {
		k = f
		goto b
	}
	I = 1
	switch H - 43 {
	case 0:
		J = I
		goto c
	default:
	case 2:
		goto m
	}
	K = f - 1
	L = r
	N = I
n:
	O = 0
	P = L - 48
	if uint32(P) <= 9 {
		goto o
	}
	t = O
p:
	if N != 0 {
		goto q
	}
	V = t
r:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*float64)(unsafe.Add(a, uint32(u)+24))
	aA = *(*float64)(unsafe.Add(a, uint32(u)+32))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(u)+68)))
	W = 0
	g = Fn5549(m, j, G-j, V, az, aA, ak, W, W)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = am
	an = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(v)+20))
	Fn5441(m, g, an, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	X = 16
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + X
	as = Fn9116(m, b+X, 1024, 8431240, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = g
	av = Fn11300(m, au, b+16, as, b+1040)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Y = F - 1
	if Y != 0 {
		F = Y
		q = q + 4
		goto l
	}
	goto e
f:
	c = w
	d = e
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(d+28))) = c + 7
	*(*int32)(unsafe.Add(a, uint32(d+24))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(d+20))) = c + 5
	y = 4
	*(*int32)(unsafe.Add(a, uint32(d+16))) = c + y
	*(*int32)(unsafe.Add(a, uint32(d+12))) = c + 3
	z = 8
	*(*int32)(unsafe.Add(a, uint32(d+z))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(d+y))) = c + 1
	l = c + z
	if l != l2&-8 {
		c = l
		d = d + 32
		goto s
	}
	if x == 0 {
		goto i
	}
	n = l
	goto g
j:
	h = l2<<2 + e - 4
	i = l2
t:
	ac = 25712360
	ay = *(*int64)(unsafe.Add(a, _consts[49]))
	Z = ay*6364136223846793005 + 1
	*(*int64)(unsafe.Add(a, _consts[49])) = Z
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	D = 2
	E = e + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(Z)>>33))), float64(4.656612873077393e-10)), base.F64_convert_i32_u(i)))<<(uint(D)%32)
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	*(*int32)(unsafe.Add(a, uint32(E))) = ad
	if uint32(D) < uint32(i) {
		h = h - 4
		i = i - 1
		goto t
	}
	goto k
c:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	K = f
	L = ai
	N = J
	goto n
m:
	J = 0
	goto c
o:
	s = K + 1
	Q = P
	R = O
u:
	S = 10
	T = R*S - Q
	aj = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	U = aj - 48
	if uint32(U) < uint32(S) {
		s = s + 1
		Q = U
		R = T
		goto u
	}
	t = T
	goto p
q:
	V = 0 - t
	goto r
}
func Fn6567(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b3, g, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, K, cf, U int32
	var V, W, cg, b, as, X, at, ag, ch, au, ci, av, aw, ax, cj, ck int32
	var ay, az, aA, aB, cl, aC, aD, ah, q, aE, ai, aF, r, aG, aj, aH int32
	var ak, aI, aJ, aK, aL, aM, al, aN, aO, aP, aQ, aR, aS, aT, aU, am int32
	var an, aV, aW, cm, L, t, cn, Y, co, cp, cq, aX, cr int32
	var s, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, u, h, cI, cJ, o, ao, aY, d, aZ, c, v, cK, w, e, x int64
	var i, cL, p, cM, y, z, j, cN, cO, A, k, cP, Z, B, l, cQ int64
	var cR, N, C, n, a0, a1, f, cS, cT, a2, a3, a4, a5, a6, a7, cU int64
	var cV, O, a8, a9, ba, bb, D, cW, cX, bc, bd, be, bf, E, bg, bh int64
	var bi, bj, cY, cZ, bk, bl, bm, bn, F, G, bo, bp, bq, br, c0, c1 int64
	var c2, bs, bt, H, bu, bv, bw, bx, by, bz, I, c3, c4, c5, bA, bB int64
	var bC, bD, c6, c7, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int64
	var bQ, bR, bS, ap, J, aa, c8, P, bT, c9, da, bU, aq, db, ab, dc int64
	var bV, bW, dd, Q, bX, de, df, bY, bZ, dg, R, dh, b0, di, b1, dj int64
	var ac, dk, dl, S, dm, dn, do, ad, dp, dq, ae, dr, ds, T, dt, du int64
	var dv, af, dw, dx, b2, ar, dy, dz, dA, dB, dC, dD, dE, dF int64
	b3 = m.G0
	g = b3 - 32
	m.G0 = g
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 24
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 20
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 28
	b5 = Fn9565(m, b4, 8514543, g)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 == -1 {
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if b9 != 32 {
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cc != 32 {
		goto e
	}
	K = Fn9468(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(K))) = 94489280513
	U = K + 16
	V = *(*int32)(unsafe.Add(a, uint32(g)+28))
	W = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cg = m.G0
	b = cg - 192
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	cs = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(V)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(V)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(W)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(W)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cz
	as = 0
	X = as
	at = as
f:
	ag = b - -64 + X
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	au = b + X
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	av = at + ch + ci
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(av)
	aw = 1
	ax = ag + aw
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(au+aw))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	ay = 8
	az = cj + (ck + int32(uint32(av)>>(uint(ay)%32)))
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(az)
	aA = X + 2
	if 32 != aA {
		X = aA
		at = int32(uint32(az) >> (uint(ay) % 32))
		goto f
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cH
	aB = b + 128
	cl = *(*int32)(unsafe.Add(a, uint32(b+188)))
	u = base.I64_extend_i32_u(int32(uint32(cl) >> 3))
	h = -683901
	cI = int64(*(*uint16)(unsafe.Add(a, uint32(b+170))))
	aC = b + 172
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(aC))))
	o = 16
	ao = 2031616
	aY = u*h + (cI | cJ<<(uint(o)%64)&ao)
	d = -1048576
	aZ = aY - d
	c = 21
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	ah = 5
	q = 2097151
	v = aZ>>(uint(c)%64) + base.I64_extend_i32_u(int32(uint32(aD)>>(uint(ah)%32))&q)
	aE = b + 177
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(aE))))
	w = 7
	e = 2097151
	x = int64(uint64(cK)>>(uint(w)%64)) & e
	i = -997805
	ai = b + 151
	aF = *(*int32)(unsafe.Add(a, uint32(ai)))
	r = 24
	aG = b + 155
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(aG))))
	p = 8
	aj = b + 156
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(aj))))
	y = 2
	aH = *(*int32)(unsafe.Add(a, uint32(b+180)))
	ak = 4
	z = base.I64_extend_i32_u(int32(uint32(aH)>>(uint(ak)%32)) & q)
	j = 654183
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(b+176))))
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(aE))))
	A = int64(uint64(base.I64_extend_i32_u(int32(uint32(aD)>>(uint(r)%32)))|cN<<(uint(p)%64)|cO<<(uint(o)%64))>>(uint(y)%64)) & e
	k = 136657
	aI = b + 185
	cP = int64(*(*uint32)(unsafe.Add(a, uint32(aI))))
	Z = 6
	B = int64(uint64(cP)>>(uint(Z)%64)) & e
	l = 666643
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(b+184))))
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(aI))))
	N = 1
	C = int64(uint64(base.I64_extend_i32_u(int32(uint32(aH)>>(uint(r)%32)))|cQ<<(uint(p)%64)|cR<<(uint(o)%64))>>(uint(N)%64)) & e
	n = 470296
	a0 = x*i + int64(uint64(base.I64_extend_i32_u(int32(uint32(aF)>>(uint(r)%32)))|cL<<(uint(p)%64)|cM<<(uint(o)%64))>>(uint(y)%64))&e + z*j + A*k + B*l + C*n
	a1 = a0 - d
	f = -2097152
	aJ = b + 149
	cS = int64(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(ai))))
	a2 = x*n + (cS | cT<<(uint(o)%64)&ao) + z*l + A*j
	a3 = a2 - d
	a4 = base.I64_extend_i32_u(int32(uint32(aF)>>(uint(ah)%32))&q) + x*j + z*n + A*i + C*l + int64(uint64(a3)>>(uint(c)%64))
	a5 = a4 - d
	a6 = v*h + a0 - a1&f + a5>>(uint(c)%64)
	a7 = a6 - d
	aK = b + 164
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(b+168))))
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(b+169))))
	O = 3
	aM = 6
	a8 = base.I64_extend_i32_u(int32(uint32(aL)>>(uint(aM)%32))&q) + u*i + B*k + C*h
	a9 = a8 - d
	ba = u*k + int64(uint64(base.I64_extend_i32_u(int32(uint32(aL)>>(uint(r)%32)))|cU<<(uint(p)%64)|cV<<(uint(o)%64))>>(uint(O)%64)) + B*h + a9>>(uint(c)%64)
	bb = ba - d
	D = aY - aZ&f + bb>>(uint(c)%64)
	al = b + 143
	aN = *(*int32)(unsafe.Add(a, uint32(al)))
	aO = b + 147
	cW = int64(*(*uint8)(unsafe.Add(a, uint32(aO))))
	aP = b + 148
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(aP))))
	bc = base.I64_extend_i32_u(int32(uint32(aN)>>(uint(aM)%32))&q) + A*l
	bd = bc - d
	be = x*l + int64(uint64(base.I64_extend_i32_u(int32(uint32(aN)>>(uint(r)%32)))|cW<<(uint(p)%64)|cX<<(uint(o)%64))>>(uint(O)%64)) + A*n + int64(uint64(bd)>>(uint(c)%64))
	bf = be - d
	E = ba - bb&f
	bg = a2 - a3&17592183947264 + int64(uint64(bf)>>(uint(c)%64)) + v*i + D*k + E*h
	bh = bg - d
	bi = a4 + v*k - a5&f + D*h + bh>>(uint(c)%64)
	bj = bi - d
	aQ = b + 159
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(b+163))))
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(aK))))
	bk = base.I64_extend_i32_u(int32(uint32(aR)>>(uint(ak)%32))&q) + x*h + z*k + u*n + B*j + C*i
	bl = bk - d
	bm = z*h + int64(uint64(base.I64_extend_i32_u(int32(uint32(aR)>>(uint(r)%32)))|cY<<(uint(p)%64)|cZ<<(uint(o)%64))>>(uint(N)%64))&e + u*j + B*i + C*k + bl>>(uint(c)%64)
	bn = bm - d
	F = a8 - a9&f + bn>>(uint(c)%64)
	G = bm - bn&f
	bo = bc - bd&8796090925056 + v*n + D*j + E*i + F*k + G*h
	bp = bo - d
	bq = be - bf&9223372036852678656 + v*j + D*i + E*k + F*h + bp>>(uint(c)%64)
	br = bq - d
	aS = b + 138
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = b + 142
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(aU))))
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(al))))
	c2 = int64(*(*uint32)(unsafe.Add(a, uint32(aj))))
	bs = x*k + int64(uint64(c2)>>(uint(w)%64))&e + z*i + A*h + u*l + B*n + C*j + a1>>(uint(c)%64)
	bt = bs - d
	H = bk - bl&f + bt>>(uint(c)%64)
	bu = base.I64_extend_i32_u(int32(uint32(aT)>>(uint(ak)%32))&q) + D*l + E*n + F*j + G*i + H*k
	bv = bu - d
	bw = v*l + int64(uint64(base.I64_extend_i32_u(int32(uint32(aT)>>(uint(r)%32)))|c0<<(uint(p)%64)|c1<<(uint(o)%64))>>(uint(N)%64))&e + D*n + E*j + F*i + G*k + H*h + bv>>(uint(c)%64)
	bx = bw - d
	by = bs - bt&f + a7>>(uint(c)%64)
	bz = by - d
	I = bz >> (uint(c) % 64)
	am = b + 135
	c3 = int64(*(*uint32)(unsafe.Add(a, uint32(am))))
	an = b + 130
	aV = *(*int32)(unsafe.Add(a, uint32(an)))
	aW = b + 134
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(aW))))
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(am))))
	bA = F*l + int64(uint64(base.I64_extend_i32_u(int32(uint32(aV)>>(uint(r)%32)))|c4<<(uint(p)%64)|c5<<(uint(o)%64))>>(uint(y)%64))&e + G*n + H*j
	bB = bA - d
	bC = E*l + int64(uint64(c3)>>(uint(w)%64))&e + F*n + G*j + H*i + bB>>(uint(c)%64)
	bD = bC - d
	c6 = int64(*(*uint16)(unsafe.Add(a, uint32(aB))))
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(an))))
	bE = H*l + (c6 | c7<<(uint(o)%64)&ao)
	bF = bE - d
	bG = base.I64_extend_i32_u(int32(uint32(aV)>>(uint(ah)%32))&q) + G*l + H*n + bF>>(uint(c)%64)
	bH = bG - d
	bI = bE - bF&f + I*l
	bJ = I*n + bG - bH&f + bI>>(uint(c)%64)
	bK = I*j + bA - bB&f + bH>>(uint(c)%64) + bJ>>(uint(c)%64)
	bL = bC + I*i - bD&f + bK>>(uint(c)%64)
	bM = I*k + bu - bv&f + bD>>(uint(c)%64) + bL>>(uint(c)%64)
	bN = bw + I*h - bx&f + bM>>(uint(c)%64)
	bO = bo - bp&f + bx>>(uint(c)%64) + bN>>(uint(c)%64)
	bP = bq - br&f + bO>>(uint(c)%64)
	bQ = bg - bh&f + br>>(uint(c)%64) + bP>>(uint(c)%64)
	bR = bi - bj&f + bQ>>(uint(c)%64)
	bS = a6 - a7&f + bj>>(uint(c)%64) + bR>>(uint(c)%64)
	ap = bS>>(uint(c)%64) + (by - bz&f)
	J = ap >> (uint(c) % 64)
	aa = J*l + bI&e
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(aa)
	c8 = int64(uint64(aa) >> (uint(p) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+129))) = uint8(c8)
	P = J*n + bJ&e + aa>>(uint(c)%64)
	bT = 11
	c9 = int64(uint64(P) >> (uint(bT) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+132))) = uint8(c9)
	da = int64(uint64(P) >> (uint(O) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+131))) = uint8(da)
	bU = 31
	aq = 5
	db = int64(uint64(aa)>>(uint(o)%64))&bU | P<<(uint(aq)%64)
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(db)
	ab = J*j + bK&e + P>>(uint(c)%64)
	dc = int64(uint64(ab) >> (uint(Z) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(dc)
	bV = 1572864
	bW = 19
	dd = ab<<(uint(y)%64) | int64(uint64(P&bV)>>(uint(bW)%64))
	*(*uint8)(unsafe.Add(a, uint32(b+133))) = uint8(dd)
	Q = J*i + bL&e + ab>>(uint(c)%64)
	bX = 9
	de = int64(uint64(Q) >> (uint(bX) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+137))) = uint8(de)
	df = int64(uint64(Q) >> (uint(N) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+136))) = uint8(df)
	bY = 2080768
	bZ = 14
	dg = Q<<(uint(w)%64) | int64(uint64(ab&bY)>>(uint(bZ)%64))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(dg)
	R = J*k + bM&e + Q>>(uint(c)%64)
	dh = int64(uint64(R) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(b+140))) = uint8(dh)
	b0 = 4
	di = int64(uint64(R) >> (uint(b0) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+139))) = uint8(di)
	b1 = 17
	dj = R<<(uint(b0)%64) | int64(uint64(Q&1966080)>>(uint(b1)%64))
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(dj)
	ac = J*h + bN&e + R>>(uint(c)%64)
	dk = int64(uint64(ac) >> (uint(w) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(dk)
	dl = ac<<(uint(N)%64) | int64(uint64(R&1048576)>>20)
	*(*uint8)(unsafe.Add(a, uint32(b+141))) = uint8(dl)
	S = bO&e + ac>>(uint(c)%64)
	dm = int64(uint64(S) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(b+145))) = uint8(dm)
	dn = int64(uint64(S) >> (uint(y) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+144))) = uint8(dn)
	do = S<<(uint(Z)%64) | int64(uint64(ac&2064384)>>15)
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(do)
	ad = bP&e + S>>(uint(c)%64)
	dp = int64(uint64(ad) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(dp)
	dq = int64(uint64(ad) >> (uint(aq) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(dq)
	ae = bQ&e + ad>>(uint(c)%64)
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(ae)
	dr = ad<<(uint(O)%64) | int64(uint64(S&1835008)>>18)
	*(*uint8)(unsafe.Add(a, uint32(b+146))) = uint8(dr)
	ds = int64(uint64(ae) >> (uint(p) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+150))) = uint8(ds)
	T = bR&e + ae>>(uint(c)%64)
	dt = int64(uint64(T) >> (uint(bT) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+153))) = uint8(dt)
	du = int64(uint64(T) >> (uint(O) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+152))) = uint8(du)
	dv = int64(uint64(ae)>>(uint(o)%64))&bU | T<<(uint(aq)%64)
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(dv)
	af = bS&e + T>>(uint(c)%64)
	dw = int64(uint64(af) >> (uint(Z) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(dw)
	dx = af<<(uint(y)%64) | int64(uint64(T&bV)>>(uint(bW)%64))
	*(*uint8)(unsafe.Add(a, uint32(b+154))) = uint8(dx)
	b2 = af >> (uint(c) % 64)
	ar = b2 + ap&e
	dy = int64(uint64(ar) >> (uint(b1) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(dy)
	dz = int64(uint64(ar) >> (uint(bX) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+158))) = uint8(dz)
	dA = ar<<(uint(w)%64) | int64(uint64(af&bY)>>(uint(bZ)%64))
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(dA)
	dB = base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(b2)+base.I32_wrap_i64(ap)) >> 1))
	*(*uint8)(unsafe.Add(a, uint32(b+157))) = uint8(dB)
	dC = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(U))) = dF
	cm = m.G0
	L = cm - 16
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = b + 128
	t = 0
g:
	cn = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(cn+t))) = uint8(Y)
	co = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*uint8)(unsafe.Add(a, uint32(co+t+1))) = uint8(Y)
	cp = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*uint8)(unsafe.Add(a, uint32(cp+t+2))) = uint8(Y)
	cq = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*uint8)(unsafe.Add(a, uint32(cq+t+3))) = uint8(Y)
	aX = t + 4
	if 64 != aX {
		t = aX
		goto g
	}
	m.G0 = b + 192
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	cr = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+48)) = uint8(cr)
b:
	m.G0 = g + 32
	return
a:
	return
c:
	b7 = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn6481(m, b7)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
d:
	ca = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn9541(m, ca, 1, 8749546, 0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto b
e:
	cd = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn9541(m, cd, 2, 8749546, 0)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7080(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ad, d, ae, f, af, ag, ah, g, F, ai, aj, G, e, H, ak, o int32
	var I, al, am, b, an, ao, j, J, ap, aq, ar, K, as, L, at, N int32
	var O, k, au, av, P, p, q, aw, ax, c, Q, ay, az, r, s, aA int32
	var R, t, S, l, n, aB, T, aC, aD, U, u, V, v, w, x, aE int32
	var aF, W, aG, h, aH, aI, X, aJ, aK, aL, aM, aN, aO, Y, aP, aQ int32
	var aR, aS, aT, Z, aU, aV, aW, aX, aa, y, aY, aZ, z, i, a0, a1 int32
	var A, B, a2, ab, a3, C, D, a4, ac, E, a5 int32
	_ = ay
	ad = m.G0
	d = ad - 32
	m.G0 = d
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 20
	ag = Fn9565(m, ae, 9069318, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == -1 {
		goto b
	}
	g = f + -64
	F = f - 44
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	if ai != 0 {
		goto p
	}
q:
	z = f - 16
	i = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if a0&4 != 0 {
		goto r
	}
	if i != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
h:
	*(*int32)(unsafe.Add(a, uint32(f-20))) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(f-40)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = a5
b:
	m.G0 = d + 32
	return
a:
	return
p:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	G = *(*int32)(unsafe.Add(a, uint32(aj)))
	e = G + -64
	H = f - 48
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	o = ak
	I = 0
t:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if al == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	b = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 1
	ao = *(*int32)(unsafe.Add(a, uint32(G-8)))
	if ao == 0 {
		goto u
	}
	aw = Fn7071(m, d+24, e, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == -1 {
		goto v
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q == 0 {
		goto w
	}
	r = Q
x:
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	R = *(*int32)(unsafe.Add(a, uint32(s+(aA|r)<<2)))
	if R == -1 {
		goto y
	}
	t = R + s
	S = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if S == c {
		v = t
		goto i
	}
	l = t
	n = S
z:
	aB = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aB != r {
		goto e
	}
	if n == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T != aC {
		goto e
	}
	aD = Fn28009(m, n+16, c+16, T)
	a = m.M
	if aD == 0 {
		v = l
		goto i
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if U == -1 {
		goto A
	}
	u = U + s
	V = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if V != c {
		l = u
		n = V
		goto z
	}
	v = u
i:
	w = v
j:
	x = base.B2i32(w != 0)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aE&64 != 0 {
		h = x
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	W = aF - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		h = x
		goto d
	}
	Fn9443(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	h = x
d:
	aH = *(*int32)(unsafe.Add(a, _consts[50]))
	if aH != 0 {
		goto B
	}
	if h != 0 {
		goto k
	}
	aM = Fn7074(m, g, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != -1 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = aO - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y == 0 {
		goto C
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aQ&-1008 != 0 {
		goto l
	}
	Fn11215(m, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
l:
	aS = *(*int32)(unsafe.Add(a, _consts[50]))
	if aS != 0 {
		goto b
	}
c:
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	aa = 1
	y = I + aa
	aY = *(*int32)(unsafe.Add(a, uint32(f-56)))
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(y) < uint32(aZ) {
		o = aX + y*(aY<<(uint(aa)%32)&8^24)
		I = y
		goto t
	}
	goto q
u:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = 0
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ap&4 != 0 {
		goto D
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(L+(at|j)<<2)))
	if N == -1 {
		p = J
		goto f
	}
	O = N
E:
	k = O + L
	au = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if au != j {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if av != 0 {
		goto m
	}
	q = k
n:
	h = base.B2i32(q != 0)
	goto d
f:
	q = p
	goto n
D:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(j) < uint32(aq) {
		goto F
	}
G:
	q = 0
	goto n
F:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = ar + j<<4
	as = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if as != 0 {
		p = K
		goto f
	}
	goto G
H:
	p = J
	goto f
m:
	P = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if P != -1 {
		O = P
		goto E
	}
	goto H
v:
	h = 1
	goto d
w:
	ay = Fn11774(m, c)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = az
	goto x
y:
	w = 0
	goto j
A:
	w = 0
	goto j
B:
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	X = aI - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X == 0 {
		goto I
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aK&-1008 != 0 {
		goto b
	}
	Fn11215(m, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
I:
	Fn11600(m, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
k:
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = aT - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z == 0 {
		goto J
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aV&-1008 != 0 {
		goto c
	}
	Fn11215(m, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto c
C:
	Fn11600(m, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto l
J:
	Fn11600(m, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(z))) = E
	goto h
o:
	E = i
	goto g
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	C = 0
	D = a3 + 8
K:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if a4 != 0 {
		E = C
		goto g
	}
	ac = C + 1
	if i != ac {
		C = ac
		D = D + 24
		goto K
	}
	goto o
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	A = 0
	B = a1 + 8
M:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if a2 != 0 {
		E = A
		goto g
	}
	ab = A + 1
	if i != ab {
		A = ab
		B = B + 16
		goto M
	}
	goto o
r:
	if i != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	goto h
}
func Fn7950(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, e, o, h, p, f, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, i, b, F, j, c, d, G, k, H, I, J int32
	var K, L, l, N, O, g, P, Q, R, S, T, U int32
	n = m.G0
	e = n - 16
	m.G0 = e
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 1 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch r - 1 {
	case 0:
		goto d
	case 1, 2:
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
	T = *(*int32)(unsafe.Add(a, _consts[53]))
	U = *(*int32)(unsafe.Add(a, uint32(T)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
a:
	m.G0 = e + 16
	return
c:
	h = 1
	Fn9529(m, h, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	f = 0
	Fn9530(m, 1, f, f, f, f)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto a
	}
b:
	return
k:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	l = Fn11333(m, 25642860, L)
	a = m.M
	if l == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	g = O
m:
	if g != 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, _consts[53]))
	S = *(*int32)(unsafe.Add(a, uint32(R)+192))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	goto a
j:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	i = *(*int32)(unsafe.Add(a, uint32(E)+16))
	b = *(*int32)(unsafe.Add(a, uint32(i)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if F&4 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if I&64 != 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
i:
	C = *(*int32)(unsafe.Add(a, _consts[53]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+184))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	goto a
h:
	A = *(*int32)(unsafe.Add(a, _consts[53]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+120))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	goto a
g:
	y = *(*int32)(unsafe.Add(a, _consts[53]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+220))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	goto a
f:
	w = *(*int32)(unsafe.Add(a, _consts[53]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+216))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	goto a
e:
	u = *(*int32)(unsafe.Add(a, _consts[53]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+212))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	goto a
d:
	s = *(*int32)(unsafe.Add(a, _consts[53]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+248))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	goto a
o:
	j = b + 16
	c = Fn28022(m, j)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	k = d + 16
	if c != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c+k))) = uint8(H)
	goto a
q:
	base.MemoryCopy(m, k, j, c)
	goto r
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
l:
	g = 0
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	P = Fn11854(m, 0, 9234525, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	goto a
}
func Fn8140(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, N, c, s, O, t, P, h, u, v, w, Q, R, S, T, U int32
	var x, e, V, b, y, f, i, z, A, W, j, X, Y, g, B, k int32
	var C, D, Z, d, E, aa, l, F, n, ab, G, o, ac, ad, ae, H int32
	var I, af, ag, ah, p, ai, J, aj, K, q, L, ak int32
	_ = ad
	r = 0
	N = m.G0
	c = N - 16
	m.G0 = c
	s = 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if O != s {
		goto f
	}
	h = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u != 4 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	e = x
h:
	V = m.G0
	b = V - 16
	m.G0 = b
	if e < 0 {
		goto i
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(Y)
	g = e
	B = b + 15
j:
	k = B - 1
	C = 10
	D = base.I32_div_u_s(g, C)
	Z = g - D*C | 48
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(Z)
	if 9 < uint32(g) {
		g = D
		B = k
		goto j
	}
	d = k
k:
	E = 0
	aa = Fn28022(m, d)
	a = m.M
	l = aa + d
	if d == E {
		goto b
	}
	if l == 0 {
		goto b
	}
	F = 1
	if uint32(l) <= uint32(d) {
		o = F
		goto d
	}
	n = d
l:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if 10 <= uint32((ab-48)&255) {
		goto b
	}
	G = n + 1
	if l != G {
		n = G
		goto l
	}
	o = F
d:
	if o == 0 {
		goto m
	}
	H = E
n:
	m.G0 = b + 16
	if H == -1 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn9655(m, af, I, 8448339, 4, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
o:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	if J&65280 == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aj + 1
c:
	m.G0 = c + 16
	return
e:
	Fn9530(m, L, q, 0, q, K)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
f:
	t = 1
	Fn9529(m, t, t)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		K = r
		q = r
		L = s
		goto e
	}
a:
	return
g:
	v = 1
	if u == v {
		goto p
	}
	S = Fn9553(m, h, c+12, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		K = h
		q = v
		L = 9
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = U
	goto h
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(w)+16))
	Fn9652(m, Q, w, 8448339, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto o
i:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(y)
	f = y - e
	i = b + 14
q:
	z = 10
	A = base.I32_div_u_s(f, z)
	W = f - A*z | 48
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(W)
	j = i - 1
	if 9 < uint32(f) {
		f = A
		i = j
		goto q
	}
	X = 45
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(X)
	d = j
	goto k
b:
	o = 0
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8448339
	ac = *(*int32)(unsafe.Add(a, _consts[54]))
	ad = Fn10008(m, ac, 0, 8923221, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	H = -1
	goto n
}
func Fn8177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var u, b, k, l, v, w, x, y, z, A, n, o, B, C, D, E int32
	var F, G, H, I, J, K, L, N, O, P, Q, R, S, c, p, e int32
	var f, g, T, h, q, i, d, r, s, U, V, W, X, Y, j, Z int32
	var aa, ab, ac, ad, ae, t int32
	_, _, _, _, _, _ = z, F, I, R, X, ac
	u = m.G0
	b = u - 176
	m.G0 = b
	k = b + 92
	base.MemoryFill(m, k, int32(0), int32(84))
	l = Fn8273(m, k, l0, l0+l1, 23096680)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l != 0 {
		goto e
	}
	if l2 != 0 {
		goto f
	}
g:
	L = Fn8263(m, b+92, 23096680)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if c == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if p == 0 {
		goto c
	}
	e = p - c
	switch e {
	case 0:
		goto c
	case 1:
		i = c
		d = e
		goto d
	default:
	}
	f = c
	g = e
i:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if T != 48 {
		goto j
	}
	h = 1
	q = g - h
	if uint32(h) < uint32(q) {
		f = f + h
		g = q
		goto i
	}
	i = c + e - 1
	d = 1
d:
	if d != 0 {
		goto k
	}
l:
	r = b + 8
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(r+d))) = uint8(s)
	U = Fn28006(m, r, s, 10)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if 0 <= U {
		goto c
	}
m:
	if l4 != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[54]))
	X = Fn9987(m, W, 8845980, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	Fn8272(m, b+92, 23096680)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	t = 0
n:
	m.G0 = b + 176
	return t
o:
	ab = *(*int32)(unsafe.Add(a, _consts[55]))
	ac = Fn9987(m, ab, 9089379, 0)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		goto b
	}
a:
	return 0
e:
	w = *(*int32)(unsafe.Add(a, _consts[56]))
	if w != 0 {
		goto p
	}
	if l4 != 0 {
		goto b
	}
	if l != 1 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, _consts[54]))
	z = Fn9987(m, y, 8923386, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
p:
	Fn9518(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	n = b + 8
	base.MemoryFill(m, n, int32(0), int32(84))
	o = Fn8283(m, n, b+92, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o != 0 {
		goto q
	}
	Fn8272(m, b+92, 23096680)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.MemoryCopy(m, b+92, b+8, int32(84))
	goto g
q:
	C = *(*int32)(unsafe.Add(a, _consts[56]))
	if C != 0 {
		goto r
	}
	if l4 != 0 {
		goto b
	}
	if o == 5 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, _consts[55]))
	I = Fn9987(m, H, 9089278, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
r:
	Fn9518(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
s:
	E = *(*int32)(unsafe.Add(a, _consts[54]))
	F = Fn9987(m, E, 8785624, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
h:
	O = *(*int32)(unsafe.Add(a, _consts[56]))
	if O != 0 {
		goto t
	}
	if l4 != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[55]))
	R = Fn9987(m, Q, 9089379, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
t:
	Fn9518(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
c:
	j = Fn9498(m, 1, 176)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+172)) = uint8(aa)
	base.MemoryCopy(m, j, b+92, int32(84))
	t = j
	goto n
j:
	if 11 < uint32(g) {
		goto m
	}
	i = f
	d = g
	goto d
k:
	base.MemoryCopy(m, b+8, i, d)
	goto l
}
func Fn8320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, F, b, c, G, H, I, i, J, K, j, k, L, N, l, O int32
	var P, n, o, Q, R, p, S, T, q, r, U, V, s, W, X, t int32
	var u, v, Y, d, Z, aa, g, ab, ac, h, ad, ae, w, af, ag, x int32
	var ah, y, ai, aj, ak, z, al, A, am, an, ao, B, ap, C, aq, ar int32
	var as, D, at, E, au, av, aw, ax, ay, e int32
	f = 0
	F = m.G0
	b = F - 96
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == f {
		e = f
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if G == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + 280
	if l1 != 0 {
		goto h
	}
	k = 2
i:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if l2 != 0 {
		goto j
	}
	o = 2
k:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	if l3 != 0 {
		goto l
	}
	r = 2
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	if l4 != 0 {
		goto n
	}
	u = 2
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)+152))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(v)+6)))
	if Y&4 == 0 {
		h = v
		goto c
	}
	d = Fn9474(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+152))
	base.MemoryCopy(m, d, aa, int32(156))
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ab&64 != 0 {
		h = d
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ac + 1
	h = d
c:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+164))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+160))
	w = 0
	Fn10039(m, h, ad, ae, b, 5, b+16, w, w)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if ag == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ah - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9443(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if ak == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	al = *(*int32)(unsafe.Add(a, uint32(z)))
	A = al - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9443(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if ao == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ap = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ap - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9443(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
f:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if as == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	E = at - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9443(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
g:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aw == 0 {
		goto p
	}
	Fn11641(m, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	e = ay
b:
	m.G0 = b + 96
	return e
h:
	H = Fn28022(m, l1)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = Fn8311(m, l1, H, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if K&64 != 0 {
		goto q
	}
	j = 262
r:
	k = j
	goto i
a:
	return 0
q:
	j = 6
	goto r
j:
	L = Fn28022(m, l2)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = Fn8311(m, l2, L, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if P&64 != 0 {
		goto s
	}
	n = 262
t:
	o = n
	goto k
s:
	n = 6
	goto t
l:
	Q = Fn28022(m, l3)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = Fn8311(m, l3, Q, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if T&64 != 0 {
		goto u
	}
	q = 262
v:
	r = q
	goto m
u:
	q = 6
	goto v
n:
	U = Fn28022(m, l4)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = Fn8311(m, l4, U, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	X = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if X&64 != 0 {
		goto w
	}
	t = 262
x:
	u = t
	goto o
w:
	t = 6
	goto x
p:
	e = 0
	goto b
}
func Fn9900(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, ae, c, G, H, e, n, af, I, b, J, ag, ah, o, p, ai int32
	var K, q, L, g, h, aj, N, ak, al, O, r, P, s, i, j, am int32
	var an, ao, ap, aq, ar, t, u, as, Q, v, w, x, R, S, T, y int32
	var U, z, at, au, av, d, f, aw, A, V, ax, ay, W, az, k, aA int32
	var B, X, aB, aC, aD, aE, Y, aF, aG, C, l, aH, aI, aJ, aK, aL int32
	var D, Z, aM, aN, aO, aP, aQ, aa, aR, aS, aT, aU, aV, aW, ab, E int32
	var ac, aX, aY, ad int32
	_, _, _, _ = ag, at, aD, aP
	F = 0
	ae = m.G0
	c = ae - 48
	m.G0 = c
	if l1 == F {
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if G == 256 {
		goto i
	}
	d = l1
	f = G
j:
	if f&128 != 0 {
		goto k
	}
	switch f - 69 {
	case 0:
		goto l
	default:
	case 3:
		goto m
	}
	if f&64 != 0 {
		goto a
	}
	ab = int32(uint32(f) >> 8)
	if ab == 0 {
		goto a
	}
	E = d + 8
	ac = ab
n:
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	Fn9900(m, l0, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	ad = ac - 1
	if ad != 0 {
		E = E + 4
		ac = ad
		goto n
	}
a:
	m.G0 = c + 48
	return
i:
	H = l1
o:
	e = *(*int32)(unsafe.Add(a, uint32(H)+8))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if n != 64 {
		goto d
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if af != 6 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[57]))
	b = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if J == 0 {
		goto p
	}
	o = J
q:
	p = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = *(*int32)(unsafe.Add(a, uint32(p+(ai|o)<<2)))
	if K == -1 {
		goto r
	}
	q = K + p
	L = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if L == b {
		s = q
		goto e
	}
	g = q
	h = L
s:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aj != o {
		goto c
	}
	if h == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if N != ak {
		goto c
	}
	al = Fn28009(m, h+16, b+16, N)
	a = m.M
	if al == 0 {
		s = g
		goto e
	}
c:
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if O == -1 {
		goto t
	}
	r = O + p
	P = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if P != b {
		g = r
		h = P
		goto s
	}
	s = r
e:
	i = s
f:
	if i != 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, _consts[53]))
	t = *(*int32)(unsafe.Add(a, uint32(ar)+88))
	if b == t {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if u == as {
		goto v
	}
w:
	at = Fn11305(m, l0, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto a
x:
	d = e
	f = n
	goto j
d:
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(av)
	if n == 256 {
		H = e
		goto o
	}
	goto x
p:
	ag = Fn11774(m, b)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = ah
	goto q
r:
	i = 0
	goto f
t:
	i = 0
	goto f
u:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if am != 1 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ap = m.T0[ao].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		*(*uint8)(unsafe.Add(a, uint32(j)+9)) = uint8(ap)
		goto a
	}
b:
	return
v:
	Q = 16
	v = 0
	if u == v {
		z = v
		goto g
	}
	w = b + Q
	x = t + Q
	R = u
y:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if S == T {
		goto z
	}
	z = S - T
g:
	if z == 0 {
		goto a
	}
	goto w
z:
	y = 1
	U = R - y
	if U != 0 {
		w = w + y
		x = x + y
		R = U
		goto y
	}
	z = v
	goto g
k:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aw == 0 {
		goto a
	}
	A = d + 12
	V = F
A:
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn9900(m, l0, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	W = V + 1
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(W) < uint32(az) {
		A = A + 4
		V = W
		goto A
	}
	goto a
m:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+32))
	C = 0
	l = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Fn11260(m, c, aH, C, C)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(aJ)
	Fn9900(m, c, aG)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aL != 0 {
		goto B
	}
C:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if aS == 1 {
		goto D
	}
E:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aU != 0 {
		goto F
	}
h:
	Fn11320(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	goto a
l:
	k = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if k == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aA == 0 {
		goto a
	}
	B = k + 12
	X = 0
G:
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aD = Fn11305(m, l0, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	Y = X + 1
	aF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(Y) < uint32(aF) {
		B = B + 4
		X = Y
		goto G
	}
	goto a
B:
	D = l + 12
	Z = C
H:
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	aP = Fn11316(m, c, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	aa = Z + 1
	aR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(aa) < uint32(aR) {
		D = D + 4
		Z = aa
		goto H
	}
	goto C
D:
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(aT)
	goto E
F:
	Fn11328(m, l0, c, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	goto h
	goto h
}
func Fn9926(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, d, T, i, U, g, B, j, V, C, W, e, X, Y, Z, aa int32
	var ab, b, h, D, ac, f, ad, ae, af, ag, c, k, ah, E, l, n int32
	var o, F, G, H, p, I, q, r, ai, aj, J, ak, al, am, K, an int32
	var ao, s, ap, aq, t, ar, u, v, as, L, w, x, y, N, O, P int32
	var z, Q, A, at, au, R, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	_, _ = av, ax
	S = m.G0
	d = S - 32
	m.G0 = d
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if T != 256 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if U != 64 {
		goto b
	}
	g = l2
l:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if 4 <= uint32(B-512) {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	g = az
	goto l
n:
	Fn9882(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = d + 32
	return
b:
	aA = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(d) <= uint32(aA) {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn9910(m, l0, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn9911(m, aB, l0, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
m:
	if B != 256 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if V != 64 {
		goto b
	}
	C = j + 8
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if W == 6 {
		goto o
	}
	Z = Fn11655(m, C)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = Z
	h = ab
e:
	D = h + 8
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if ac == 6 {
		goto p
	}
	af = Fn11655(m, D)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = af
f:
	if b == c {
		r = 1
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k != ah {
		r = 0
		goto g
	}
	E = 16
	l = 0
	if k == l {
		q = l
		goto h
	}
	n = b + E
	o = c + E
	F = k
q:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if G == H {
		goto r
	}
	q = G - H
h:
	r = base.B2i32(q == 0)
g:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ai&64 != 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	J = aj - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto i
	}
	Fn9443(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
i:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if al&64 != 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	K = am - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto j
	}
	Fn9443(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
j:
	if r == 0 {
		goto b
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if ao != 256 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if ap != 64 {
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if aq != 6 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ar = *(*int32)(unsafe.Add(a, _consts[53]))
	u = *(*int32)(unsafe.Add(a, uint32(ar)+88))
	if t == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(t)+12))
	as = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v != as {
		goto d
	}
	L = 16
	w = 0
	if v == w {
		A = w
		goto k
	}
	x = t + L
	y = u + L
	N = v
s:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if O == P {
		goto t
	}
	A = O - P
k:
	if A == 0 {
		goto b
	}
d:
	at = Fn9912(m, d+8, l1, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == -1 {
		goto u
	}
	ax = Fn9906(m, l0, 31, d+8, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto c
o:
	e = *(*int32)(unsafe.Add(a, uint32(C)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if X&64 != 0 {
		b = e
		h = i
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Y + 1
	b = e
	h = i
	goto e
a:
	return
p:
	f = *(*int32)(unsafe.Add(a, uint32(D)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ad&64 != 0 {
		c = f
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
	c = f
	goto f
r:
	p = 1
	I = F - p
	if I != 0 {
		n = n + p
		o = o + p
		F = I
		goto q
	}
	q = l
	goto h
t:
	z = 1
	Q = N - z
	if Q != 0 {
		x = x + z
		y = y + z
		N = Q
		goto s
	}
	A = w
	goto k
u:
	R = 0
	av = Fn9914(m, l0, l1, R, R)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10345(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, F, G, H, d, l, n, I, o, p, J, f, K, L, g, N int32
	var O, h, P, q, Q, r, R, S, T, U, V, W, X, b, s, Y int32
	var Z, t, aa, ab, ac, u, ad, ae, c, v, w, x, af, i, y, ag int32
	var e, ah, z, ai, aj, j, ak, A, al, B, am, an, ao, k, ap, C int32
	var aq, D, ar, as, at, au int32
	var av int64
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + H
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if l != 8 {
		goto l
	}
	o = d
m:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if K == 6 {
		goto n
	}
	g = Fn11650(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if g != 0 {
		b = g
		s = g
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	h = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if P == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	r = Q - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11804(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if T&6 == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 0
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ap == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aq - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11804(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
g:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = m.G0
	m.G0 = au + 32
	return at + 56
k:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = l0 + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if ak == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	al = *(*int32)(unsafe.Add(a, uint32(A)))
	B = al - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11804(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v&65280 == 0 {
		e = c
		goto i
	}
	if v&255 == 10 {
		goto o
	}
	i = c
p:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 1
	e = i
i:
	av = *(*int64)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + ah
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(z))) = av
	goto c
e:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	t = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, s, l0+G, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ab&64 != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	u = ac - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto d
	}
	Fn9443(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae == 0 {
		goto c
	}
	if t == 0 {
		goto c
	}
	c = t
	goto h
j:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10322(m, d, l0+V, l1, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if X == 0 {
		goto c
	}
	c = 25638056
	goto h
l:
	if l != 10 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if I != 8 {
		goto j
	}
	o = n + 8
	goto m
n:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	b = 0
	s = L
	goto e
a:
	return 0
o:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = w + 8
	af = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if af == 0 {
		e = x
		goto i
	}
	i = x
	goto p
}
func Fn10674(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, D, E, f, n, o, F, p, q, G, g, H, I, h, J, K int32
	var L, c, r, N, O, P, b, Q, R, S, s, T, U, t, u, v int32
	var V, i, w, W, e, X, x, Y, Z, d, y, aa, ab, j, k, ac int32
	var z, ad, ae, l, af, A, ag, B, ah, ai, aj, ak int32
	var al, am int64
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + E
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if n != 8 {
		goto i
	}
	p = f
j:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if H == 6 {
		goto k
	}
	h = Fn11650(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if h != 0 {
		c = h
		r = h
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+K)+8)) = 0
a:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if af == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ag - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11804(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
e:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = m.G0
	m.G0 = ak + 32
	return aj + 28
h:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(q)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+20))
	b = m.T0[P].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, q, r, 3, 0, l0+N)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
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
	Fn9443(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
c:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+U != b {
		goto l
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Z != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y == 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y - 1
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+12))
	z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if z&65280 == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ad + 1
	goto a
f:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = 1
	goto a
i:
	if n != 10 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if F != 8 {
		goto f
	}
	p = o + 8
	goto j
k:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 0
	r = I
	goto d
b:
	return 0
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t&65280 == 0 {
		e = b
		goto g
	}
	if t&255 == 10 {
		goto n
	}
	i = b
o:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = W + 1
	e = i
g:
	al = *(*int64)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + X
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(x))) = al
	goto a
n:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = u + 8
	V = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if V == 0 {
		e = v
		goto g
	}
	i = v
	goto o
m:
	am = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	Fn9486(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10821(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, b, q, r, K, L, s, h, N, O, P, Q, t, c, u, v int32
	var R, i, w, x, e, S, f, j, y, k, T, U, z, A, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, B, l, af, C, D, g, ag, E int32
	var F, G, H, n, ah, o, ai, aj, d, I, ak, p int32
	J = m.G0
	b = J - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + q
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if K != 0 {
		goto h
	}
	Fn10105(m, q, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = 25638056
i:
	h = 0
	N = Fn9632(m, s, h, h, h, b+12, b+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	Fn11880(m, 8579592, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9443(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = ac
b:
	m.G0 = b + 32
	return p
c:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ak
	p = l1 + 28
	goto b
d:
	n = H << 4
	ah = *(*int32)(unsafe.Add(a, _consts[60]))
	o = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(ah-o) < uint32(n) {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = o + n
	d = o
	I = f
	goto c
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+60))
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(E) < uint32(g) {
		goto l
	}
	F = g
m:
	G = g
	H = ag + D - F
	goto d
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = *(*int32)(unsafe.Add(a, uint32(c)+44))
	C = l + af + 3
	if B&255 == 1 {
		G = l
		H = C
		goto d
	}
	D = C
	g = l
	goto e
n:
	Fn10117(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	B = ae
	goto f
h:
	s = r
	goto i
a:
	return 0
j:
	P = *(*int32)(unsafe.Add(a, _consts[50]))
	if P != 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u&4194304 != 0 {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e == 0 {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
	f = 35652360
	j = e
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if y != 2 {
		B = y
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if k&1 != 0 {
		goto r
	}
	z = k
s:
	if z == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(c)+44))
	D = A + V + 3
	g = A
	goto e
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = Q
	goto b
p:
	v = c - 48
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = R + 1
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i != 0 {
		goto t
	}
	w = 37748736
u:
	if i != 0 {
		goto v
	}
	x = t
w:
	f = u&8388608 | w
	j = x
	goto g
t:
	w = 37749512
	goto u
v:
	x = i
	goto w
q:
	f = 33554432
	j = t
	goto g
r:
	T = *(*int32)(unsafe.Add(a, _consts[62]))
	U = *(*int32)(unsafe.Add(a, uint32(T+k)))
	z = U
	goto s
l:
	F = E
	goto m
k:
	ai = Fn10060(m, n)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = ai
	I = f | 262144
	goto c
}
func Fn11020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var al, d, e, l, f, t, n, am, u, v, h, K, w, L, x, N int32
	var y, O, P, Q, z, an, R, A, S, T, o, ao, g, ap, aq, ar int32
	var as, at, au, av, j, aw, ax, ay, U, az, V, aA, aB, W, aC, aD int32
	var aE, aF, aG, aH, c, X, aI, aJ, B, C, aK, Y, D, Z, p, q int32
	var aL, aa, aM, aN, ab, E, ac, F, G, aO, k, i, ad, aP, aQ, aR int32
	var ae, aS, af, aT, ag, ah, r, aU, aV, ai, H, I, s int32
	var b, aj, J, ak float64
	_ = aI
	al = m.G0
	d = al - 16
	m.G0 = d
	e = l1
r:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l != 6 {
		goto s
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	t = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < t {
		c = f
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if t <= 47 {
		goto t
	}
u:
	u = f + 16
	v = d + 12
	h = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	w = base.B2i32(K == 45)
	L = u + w
	x = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	if base.B2i32(x == 48)&base.B2i32(2 <= uint32(n)) != 0 {
		g = h
		goto b
	}
	N = n - w
	if 10 < N {
		g = h
		goto b
	}
	if base.B2i32(N == 10)&base.B2i32(51 <= x) != 0 {
		g = h
		goto b
	}
	y = x - 48
	*(*int32)(unsafe.Add(a, uint32(v))) = y
	if K == 45 {
		goto v
	}
	O = 1
w:
	if n != O {
		goto x
	}
	o = y
y:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ao == 45 {
		goto z
	}
	if o < 0 {
		g = h
		goto b
	}
A:
	g = 1
b:
	if g == 0 {
		c = f
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = ap
i:
	ad = 0
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aP&4 != 0 {
		goto B
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af+(aT|i)<<2)))
	if ag == -1 {
		H = ad
		goto e
	}
	ah = ag
C:
	r = ah + af
	aU = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aU != i {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if aV != 0 {
		goto j
	}
	I = r
k:
	s = base.B2i32(I != 0)
f:
	m.G0 = d + 16
	return s
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	i = k
	goto i
l:
	s = 0
	goto f
D:
	Fn10548(m, e)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto l
c:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if X == 0 {
		goto E
	}
	B = X
F:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(C+(aK|B)<<2)))
	if Y == -1 {
		goto G
	}
	D = Y + C
	Z = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if Z == c {
		F = D
		goto m
	}
	p = D
	q = Z
H:
	aL = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aL != B {
		goto g
	}
	if q == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aa != aM {
		goto g
	}
	aN = Fn28009(m, q+16, c+16, aa)
	a = m.M
	if aN == 0 {
		F = p
		goto m
	}
g:
	ab = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ab == -1 {
		goto I
	}
	E = ab + C
	ac = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if ac != c {
		p = E
		q = ac
		goto H
	}
	F = E
m:
	G = F
n:
	s = base.B2i32(G != 0)
	goto f
J:
	if 1 < uint32(l) {
		goto D
	}
	if l == 0 {
		goto K
	}
	Fn11872(m, 8192, 8941669, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
L:
	aH = *(*int32)(unsafe.Add(a, _consts[63]))
	c = aH
	goto c
M:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	Fn11872(m, 2, 9243495, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	k = aE
	goto d
N:
	k = 1
	goto d
O:
	k = 0
	goto d
P:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if as&64 == 0 {
		goto Q
	}
R:
	b = *(*float64)(unsafe.Add(a, uint32(e)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(b)<<1) {
		goto S
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto T
	}
	j = base.I32_trunc_sat_f64_s(b)
o:
	if base.F64_lt(b, float64(-2.147483648e+09)) != 0 {
		goto h
	}
	if base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto h
	}
	if base.F64_eq(b, base.F64_convert_i32_s(j)) != 0 {
		goto h
	}
	Fn11652(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ax&64 != 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = ay - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	if U != 0 {
		goto p
	}
	Fn11322(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto l
U:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	e = ar + 8
	goto r
V:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	k = aq
	goto d
s:
	switch l - 2 {
	case 0:
		goto O
	case 1:
		goto N
	case 2:
		goto V
	case 3:
		goto P
	default:
		goto J
	case 7:
		goto M
	case 8:
		goto U
	}
t:
	if t != 45 {
		c = f
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((am-58)&255) < 246 {
		c = f
		goto c
	}
	goto u
v:
	O = 2
	goto w
x:
	P = w ^ -1 + n
	Q = y
	z = L + 1
W:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	R = (an - 48) & 255
	if 9 < uint32(R) {
		g = h
		goto b
	}
	A = Q*10 + R
	*(*int32)(unsafe.Add(a, uint32(v))) = A
	S = 1
	T = P - S
	if T != 0 {
		P = T
		Q = A
		z = z + S
		goto W
	}
	o = A
	goto y
z:
	if o-1 < 0 {
		g = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0 - o
	goto A
Q:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = at + 1
	goto R
S:
	Fn11653(m, b)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		j = 0
		goto o
	}
a:
	return 0
T:
	Fn11653(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aj = float64(4.294967296e+09)
	J = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), aj)), b)
	if base.F64_lt(J, float64(0)) != 0 {
		goto X
	}
	ak = J
Y:
	j = base.I32_trunc_sat_f64_u(ak)
	goto o
X:
	ak = base.F64_add(base.F64_ceil(J), aj)
	goto Y
p:
	V = 0
	aA = *(*int32)(unsafe.Add(a, _consts[50]))
	if aA == V {
		i = j
		goto i
	}
	s = V
	goto f
K:
	Fn10099(m, l2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto L
E:
	aI = Fn11774(m, c)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = aJ
	goto F
G:
	G = 0
	goto n
I:
	G = 0
	goto n
e:
	I = H
	goto k
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(i) < uint32(aQ) {
		goto Z
	}
aa:
	I = 0
	goto k
Z:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = aR + i<<4
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if aS != 0 {
		H = ae
		goto e
	}
	goto aa
q:
	H = ad
	goto e
j:
	ai = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ai != -1 {
		ah = ai
		goto C
	}
	goto q
	goto q
}
func Fn11353(m *base.Module, l0 int32) {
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
	o = *(*int32)(unsafe.Add(a, _consts[64]))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, 9156299, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = l0 + 12
	d = g
d:
	e = Fn11489(m, b+32, 0)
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
	B = *(*int32)(unsafe.Add(a, _consts[65]))
	C = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn11352(m, B, C)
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
	Fn9443(m, H)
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
	S = *(*int32)(unsafe.Add(a, _consts[65]))
	T = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn11352(m, S, T)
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
	O = *(*int32)(unsafe.Add(a, _consts[64]))
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, 9141197, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn9985(m)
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
	y = *(*int32)(unsafe.Add(a, _consts[64]))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, 9156274, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
t:
	j = f
	goto p
r:
	u = *(*int32)(unsafe.Add(a, _consts[64]))
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, 9140618, 0)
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
	K = *(*int32)(unsafe.Add(a, _consts[64]))
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, 9140618, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn11379(m *base.Module, l0 int32) {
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
	C = 9357320
o:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	Fn11873(m, ag, af, 8501188, b)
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
	ab = Fn9858(m, aa, c+-4, c+-8, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	Fn11874(m, 64, 8499924, c+-48)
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
	Fn11874(m, 64, 8500648, c+-32)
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
	q = 9357320
s:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	Fn11873(m, I, H, 8501188, c+-16)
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
func Fn12312(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn12391(m, l0)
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
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 8936540
	w = 0
	Fn12393(m, l0, 1, 114, 3, w, w, w, w, 8580673, j+16)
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
	aG = *(*int32)(unsafe.Add(a, _consts[67]))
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
	Fn12391(m, l0)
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
	ay = Fn28022(m, b)
	a = m.M
	az = b + ay
	if ay != 0 {
		goto J
	}
	R = az
K:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aO != 47 {
		aA = 9226930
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
	aR = *(*int32)(unsafe.Add(a, _consts[68]))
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
	*(*int32)(unsafe.Add(a, uint32(j))) = 9304044
	v = 0
	Fn12393(m, l0, 1, 114, 3, v, v, v, v, 8580673, j)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	i = k
	goto b
u:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	aY = *(*int32)(unsafe.Add(a, _consts[69]))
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
func Fn12343(m *base.Module, l0 int32) {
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
	Fn12410(m, O)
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
	*(*int32)(unsafe.Add(a, uint32(g))) = 9341786
	k = 0
	Fn12393(m, l0, 1, 114, 3, k, k, k, k, 8580673, g)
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
	aA = Fn12398(m, l0)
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
	n = Fn12203(m, ae, h-80)
	a = m.M
	if n != 0 {
		goto u
	}
	y = h
v:
	af = *(*int32)(unsafe.Add(a, uint32(l)+16))
	Fn12215(m, af, e, y)
	a = m.M
e:
	ag = Fn12398(m, l0)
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
func Fn12718(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, B, g, C, o, D, h, p, i, f, e, q, r, s, t, u int32
	var j, E, k, F, G, H, I, c, l, v, b, J, K, L, N, O int32
	var d, w, x, y, z, P, A, Q, R int32
	_ = D
	n = 0
	if l0 == n {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, _consts[70]))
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
	Q = *(*int32)(unsafe.Add(a, _consts[69]))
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
	E = *(*int32)(unsafe.Add(a, _consts[67]))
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
	G = *(*int32)(unsafe.Add(a, _consts[69]))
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
func Fn12761(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, p, i, G, q, r, s, X, Y, H, Z, I, t, J, K, e int32
	var u, j, L, f, k, b, N, g, d, h, O, P, v, w, x, y int32
	var l, Q, R, z, S, T, A, B, n, o, U, V, aa, W, C, D int32
	var E, F, ab int32
	c = l0
a:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if p == 67 {
		goto d
	}
	if p == 99 {
		goto d
	}
	if p == 0 {
		goto e
	}
	c = c + 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	ab = Fn28022(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab + E
	return 1
f:
	return W
e:
	W = 0
	goto f
m:
	f = e + 1
	k = u
n:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if b != 32 {
		goto o
	}
p:
	N = 1
	f = f + N
	k = k + N
	goto n
d:
	i = c + 1
	G = 8480113
	if i == G {
		goto g
	}
	if i == 0 {
		goto q
	}
	q = i
	r = G
	s = 5
r:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[71]))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[71]))))
	I = Y - Z
	if I != 0 {
		J = I
		goto s
	}
	if s == 0 {
		goto g
	}
	t = 1
	if H != 0 {
		q = q + t
		r = r + t
		s = s - t
		goto r
	}
g:
	J = 0
s:
	K = J
t:
	if K != 0 {
		c = i
		goto a
	}
	e = c + 7
	u = c + (9 - l0)
u:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if j != 32 {
		goto v
	}
w:
	L = 1
	e = e + L
	u = u + L
	goto u
q:
	K = -1
	goto t
x:
	if j != 61 {
		c = e
		goto a
	}
	goto m
h:
	goto x
v:
	if j == 11 {
		goto h
	}
	if uint32((j-14)&255) < 251 {
		goto h
	}
	goto w
y:
	switch b - 34 {
	case 0, 5:
		goto z
	case 1, 2, 3, 4:
		goto A
	default:
	}
	if b == 0 {
		W = b
		goto f
	}
A:
	T = k - 1
	A = f
	B = b
	n = T
B:
	o = B & 255
	if o == 0 {
		goto c
	}
	if o == 32 {
		goto c
	}
	if o == 59 {
		goto c
	}
	if o == 11 {
		goto i
	}
	if uint32((B-14)&255) <= 250 {
		goto i
	}
c:
	C = A
	D = T
	E = n
	F = n
	goto b
j:
	goto y
o:
	if b == 11 {
		goto j
	}
	if uint32((b-14)&255) < 251 {
		goto j
	}
	goto p
z:
	g = f + 1
	d = k
C:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if h != 32 {
		goto D
	}
E:
	O = 1
	g = g + O
	d = d + O
	goto C
F:
	if b == h {
		goto G
	}
	P = g
	v = h
	w = d
	x = d
H:
	y = v & 255
	if y == 32 {
		l = x
		goto k
	}
	if y == 0 {
		goto e
	}
	if y != 11 {
		goto I
	}
J:
	l = w + 1
k:
	Q = 1
	R = w + Q
	z = P + Q
	S = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if S != b {
		P = z
		v = S
		w = R
		x = l
		goto H
	}
	C = z
	D = d
	E = R
	F = l
	goto b
l:
	goto F
D:
	if h == 11 {
		goto l
	}
	if uint32((h-14)&255) < 251 {
		goto l
	}
	goto E
G:
	C = g
	D = d
	E = d
	F = d
	goto b
I:
	if 250 < uint32((v-14)&255) {
		l = x
		goto k
	}
	goto J
i:
	U = 1
	V = A + U
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	A = V
	B = aa
	n = n + U
	goto B
}
func Fn13099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var e, i, b, j, k, l, n, o, p, q, r, s, t, c, u, d int32
	var v, w, x, y, z, A, B, C, D, g, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, f int32
	var h int64
	e = 0
	if l0 == e {
		f = e
		goto b
	}
	if l1 == 0 {
		f = e
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[70]))
	b = m.T0[i].(func(*base.Module, int32) int32)(m, 120)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	base.MemoryFill(m, b+4, int32(0), int32(116))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l5
	if l6 != 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+16))
	R = Fn13035(m, Q+48, 10, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if 0 <= R {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = T + 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, U, V, W, 16, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[Y].(func(*base.Module, int32))(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return 0
b:
	return f
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, l, n, o, 16, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ab = Fn13035(m, aa+20, 10, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab < 0 {
		goto i
	}
d:
	f = b
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if q == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	t = *(*int32)(unsafe.Add(a, _consts[70]))
	c = m.T0[t].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, x, y, z, 16, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	B = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[B].(func(*base.Module, int32))(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
e:
	E = *(*int32)(unsafe.Add(a, uint32(g)+16))
	F = Fn13035(m, E+44, 5, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if 0 <= F {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, I, J, K, 16, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[N].(func(*base.Module, int32))(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return 0
j:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = r
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
	g = d
	goto e
l:
	D = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	goto f
k:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if v != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = c
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ad + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, ae, af, ag, 16, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn13352(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, s, Z, v, t, aa, w, x, y, o, z, A, b, B, ab, ac int32
	var ad, ae, p, c, C, h, i, q, D, af, ag, ah, ai, aj, ak, l int32
	var d, E, F, al, e, am, G, H, an, ao, I, J, ap, aq, K, L int32
	var ar, as, N, O, at, au, P, Q, av, aw, R, S, ax, ay, T, U int32
	var az, aA, f, V, n, aB, aC, g, j, k, W, X, r, Y int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(s) < uint32(Z) {
		goto d
	}
	v = int32(uint32(u) >> 2)
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	w = t - aa + 262
	if uint32(w) <= uint32(t) {
		goto f
	}
	x = 0
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(y) < uint32(o) {
		goto h
	}
	z = o
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b = A + t
	B = s + b
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(B-1))))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	p = l1
	c = s
	C = v
	h = ab
	i = ac
j:
	q = p + A
	D = q + c
	af = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if af != h {
		g = c
		j = h
		k = i
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(D-1))))
	if ag != i {
		g = c
		j = h
		k = i
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ah != ai {
		g = c
		j = h
		k = i
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aj != ak {
		g = c
		j = h
		k = i
		goto b
	}
	l = 0
k:
	d = b + l
	E = 3
	F = d + E
	al = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	e = l + q
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e+E))))
	if al != am {
		f = F
		goto a
	}
	G = 4
	H = d + G
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e+G))))
	if an != ao {
		f = H
		goto a
	}
	I = 5
	J = d + I
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e+I))))
	if ap != aq {
		f = J
		goto a
	}
	K = 6
	L = d + K
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e+K))))
	if ar != as {
		f = L
		goto a
	}
	N = 7
	O = d + N
	at = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e+N))))
	if at != au {
		f = O
		goto a
	}
	P = 8
	Q = d + P
	av = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e+P))))
	if av != aw {
		f = Q
		goto a
	}
	R = 9
	S = d + R
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e+R))))
	if ax != ay {
		f = S
		goto a
	}
	T = l + 8
	U = 10
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d+U))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e+U))))
	if az == aA {
		goto l
	}
m:
	f = T + b + 2
a:
	V = f - (b + 258)
	n = V + 258
	if n <= c {
		g = c
		j = h
		k = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = p
	if z <= n {
		goto n
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(n+b))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(V+b+257))))
	g = n
	j = aB
	k = aC
b:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(ae+p&ad<<1))))
	if uint32(W) <= uint32(x) {
		r = g
		goto c
	}
	X = C - 1
	if X != 0 {
		p = W
		c = g
		C = X
		h = j
		i = k
		goto j
	}
	r = g
c:
	if uint32(r) < uint32(o) {
		goto o
	}
	Y = o
p:
	return Y
d:
	v = u
	goto e
f:
	x = w
	goto g
h:
	z = y
	goto i
l:
	if uint32(l+2) < 250 {
		l = T
		goto k
	}
	goto m
n:
	r = n
	goto c
o:
	Y = r
	goto p
}
func Fn13899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, c, p, B, C, D, E, q, F, G, H, I, J, K, L, N int32
	var O, r, P, s, d, g, f, Q, R, S, e, h, T, U, V, W int32
	var X, Y, Z, i, aa, t, u, ab, v, ac, ad, ae, af, ag, ah, j int32
	var ai, w, x, k, aj, y, ak, al, am, an, ao, l, ap, aq, z, ar int32
	var as, at, au, av, aw, ax, n, ay, az, aA, o, aB, b int32
	A = m.G0
	c = A - 16
	m.G0 = c
	p = 2
	if l3 != 0 {
		b = p
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+2096))
	if B != 1 {
		b = p
		goto b
	}
	if l2 != 128 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if C != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if D == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if E != 0 {
		goto c
	}
	q = Fn13848(m, l0, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if uint32(q) < 2 {
		b = q
		goto b
	}
c:
	G = Fn15949(m, l1, 5, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto d
	}
	I = Fn15938(m, l1, 2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto d
	}
	K = Fn15949(m, l1, 1, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto d
	}
	N = Fn15938(m, l1, 2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+2112))
	if r == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	s = P
k:
	if 0 < s {
		goto l
	}
m:
	ac = Fn15939(m, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto n
	}
o:
	Fn15026(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn15027(m, 8976935, 506, 8443845)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	j = 0
	Fn13998(m, l0, 80, 786691, j, j)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	b = j
b:
	m.G0 = c + 16
	return b
a:
	return 0
d:
	Fn15026(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn15027(m, 8976935, 488, 8443845)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	o = 0
	Fn13998(m, l0, 80, 786691, o, o)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	b = o
	goto b
j:
	s = -1
	goto k
l:
	d = 0
p:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2112))
	f = 0
	if g == f {
		e = f
		goto e
	}
	if d < 0 {
		e = f
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if Q <= d {
		e = f
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R+d<<2)))
	e = S
e:
	h = Fn16169(m, e, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if h <= 0 {
		goto f
	}
	U = Fn15936(m, l1, h, c+12, 2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto f
	}
	W = Fn16169(m, e, c+12)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == h {
		goto q
	}
f:
	Fn15026(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn15027(m, 8976935, 500, 8443845)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	i = 0
	Fn13998(m, l0, 80, 786691, i, i)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	b = i
	goto b
q:
	t = d + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2112))
	if u == 0 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	v = ab
s:
	if t < v {
		d = t
		goto p
	}
	goto m
r:
	v = -1
	goto s
t:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+2116))
	if w == 0 {
		goto g
	}
	x = 0
	k = Fn17048(m, w, x)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if k < 0 {
		goto u
	}
	y = 520
	ak = Fn15934(m, l1, k, c+8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		l = y
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+2116))
	an = Fn17048(m, am, c+8)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == k {
		goto g
	}
	l = y
h:
	Fn15026(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn15027(m, 8976935, l, 8443845)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	z = 0
	Fn13998(m, l0, 80, 786691, z, z)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	b = x
	goto b
n:
	ae = Fn15938(m, l1, 2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto t
	}
	goto o
g:
	as = Fn15939(m, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto v
	}
i:
	Fn15026(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn15027(m, 8976935, 525, 8443845)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	n = 0
	Fn13998(m, l0, 80, 786691, n, n)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	b = n
	goto b
u:
	l = 514
	goto h
v:
	au = Fn15939(m, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		b = 1
		goto b
	}
	goto i
	goto i
}
func Fn14937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, a8, a9, ba, ag, bb, ah, bc, bd, j, k, ai, aj, I, t, be int32
	var l, ak, al, am, bf, bg, J, K, an, ao, ap, aq, ar, u, v, n int32
	var o, as, at, L, w, bh, p, au, av, aw, bi, bj, N, O, ax, ay int32
	var az, aA, aB, x, y, aC, aD, f, bk, P, bl, b, aE, bm, Q, bn int32
	var R, bo, q, bp, g, bq, br, bs, bt, bu, bv, bw, bx, by, d, bz int32
	var bA, bB, bC, bD, bE, bF, bG, e, aF, aG, S, z, bH, r, aH, aI int32
	var aJ, bI, bJ, T, U, aK, aL, aM, aN, aO, A, B, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, h, bS, bT, bU, bV, bW, bX, bY, bZ, i, aP, aQ int32
	var V, C, b0, s, aR, aS, aT, b1, b2, W, X, aU, aV, aW, aX, aY int32
	var D, E, c, aZ, b3, a0, Y, b4, F, a1, G, Z, aa, a2, a3, b5 int32
	var b6, ab, ac, ad, a4, b7, b8, ae, b9, ca, a5, a6, cb, af, H, cc int32
	a7 = m.G0
	m.G0 = a7 - 32
	a8 = m.G0
	if a8 < 0 {
		goto v
	}
	a9 = Fn14875(m, l0, l1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ag = Fn14875(m, l0, l2)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if a9 != 0 {
		goto w
	}
	ah = 1
	if ag != 0 {
		af = ah
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bc == 0 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if bd == 0 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k != 0 {
		goto x
	}
	ai = 0
y:
	if ai == 0 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if I != 0 {
		goto A
	}
	t = 1
B:
	be = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if I != be {
		u = t
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ak < l {
		u = t
		goto c
	}
	if I != 0 {
		goto C
	}
	al = -1
D:
	if l < ak {
		goto n
	}
	if l <= 0 {
		goto E
	}
	am = l<<2 - 4
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	J = am + bf
	K = bg + am
	an = l + 1
F:
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(ap) < uint32(ao) {
		u = t
		goto c
	}
	if uint32(ao) < uint32(ap) {
		goto n
	}
	aq = 4
	ar = an - 1
	if 2 <= ar {
		J = J - aq
		K = K - aq
		an = ar
		goto F
	}
	v = 0
h:
	if v != 0 {
		af = ah
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if o != 0 {
		goto G
	}
	as = 0
H:
	if as == 0 {
		goto I
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if L != 0 {
		goto J
	}
	w = 1
K:
	bh = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if L != bh {
		x = w
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(n)+4))
	au = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if au < p {
		x = w
		goto d
	}
	if L != 0 {
		goto L
	}
	av = -1
M:
	if p < au {
		goto o
	}
	if p <= 0 {
		goto N
	}
	aw = p<<2 - 4
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	N = aw + bi
	O = bj + aw
	ax = p + 1
O:
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(az) < uint32(ay) {
		x = w
		goto d
	}
	if uint32(ay) < uint32(az) {
		goto o
	}
	aA = 4
	aB = ax - 1
	if 2 <= aB {
		N = N - aA
		O = O - aA
		ax = aB
		goto O
	}
	y = 0
i:
	H = base.B2i32(y != 0)
j:
	cc = m.G0
	m.G0 = cc + 32
	return H
v:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
w:
	H = base.B2i32(ag == 0)
	goto j
g:
	H = af
	goto j
m:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+132))
	f = *(*int32)(unsafe.Add(a, uint32(aC)+128))
	if l3 != 0 {
		b = l3
		aE = 0
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	P = Fn14379(m, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if P != 0 {
		b = P
		aE = P
		goto p
	}
	H = -1
	goto j
x:
	ai = j
	goto y
z:
	if j != 0 {
		goto P
	}
	aj = base.B2i32(k != 0)
Q:
	v = aj
	goto h
P:
	aj = -1
	goto Q
A:
	t = -1
	goto B
c:
	v = u
	goto h
C:
	al = 1
	goto D
n:
	u = al
	goto c
E:
	v = 0
	goto h
G:
	as = n
	goto H
I:
	if n != 0 {
		goto R
	}
	at = base.B2i32(o != 0)
S:
	y = at
	goto i
R:
	at = -1
	goto S
J:
	w = -1
	goto K
d:
	y = x
	goto i
L:
	av = 1
	goto M
o:
	x = av
	goto d
N:
	y = 0
	goto i
p:
	Fn14384(m, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Q = Fn14386(m, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	R = Fn14386(m, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	q = Fn14386(m, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	g = Fn14386(m, b)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if g == 0 {
		goto T
	}
	br = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if br == 0 {
		goto U
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = by
V:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bz == 0 {
		goto W
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e = bG
X:
	if e != 0 {
		goto Y
	}
	aF = 0
Z:
	if aF == 0 {
		goto aa
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if S != 0 {
		goto ab
	}
	z = 1
ac:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if S != bH {
		A = z
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aH < r {
		A = z
		goto e
	}
	if S != 0 {
		goto ad
	}
	aI = -1
ae:
	if r < aH {
		goto q
	}
	if r <= 0 {
		goto af
	}
	aJ = r<<2 - 4
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	T = aJ + bI
	U = bJ + aJ
	aK = r + 1
ag:
	aL = *(*int32)(unsafe.Add(a, uint32(T)))
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(aM) < uint32(aL) {
		A = z
		goto e
	}
	if uint32(aL) < uint32(aM) {
		goto q
	}
	aN = 4
	aO = aK - 1
	if 2 <= aO {
		T = T - aN
		U = U - aN
		aK = aO
		goto ag
	}
	B = 0
k:
	if B != 0 {
		c = 1
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if bK == 0 {
		goto ah
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = bR
ai:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bS == 0 {
		goto aj
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	i = bZ
ak:
	if i != 0 {
		goto al
	}
	aP = 0
am:
	if aP == 0 {
		goto an
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if V != 0 {
		goto ao
	}
	C = 1
ap:
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if V != b0 {
		D = C
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aR < s {
		D = C
		goto f
	}
	if V != 0 {
		goto aq
	}
	aS = -1
ar:
	if s < aR {
		goto r
	}
	if s <= 0 {
		goto as
	}
	aT = s<<2 - 4
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	W = aT + b1
	X = b2 + aT
	aU = s + 1
at:
	aV = *(*int32)(unsafe.Add(a, uint32(W)))
	aW = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(aW) < uint32(aV) {
		D = C
		goto f
	}
	if uint32(aV) < uint32(aW) {
		goto r
	}
	aX = 4
	aY = aU - 1
	if 2 <= aY {
		W = W - aX
		X = X - aX
		aU = aY
		goto at
	}
	E = 0
l:
	c = base.B2i32(E != 0)
b:
	if b != 0 {
		goto au
	}
s:
	Fn14383(m, aE)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	af = c
	goto g
T:
	c = -1
	goto b
U:
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bt = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, bs, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		goto av
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bw = m.T0[f].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, Q, bv, g, b)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw != 0 {
		d = Q
		goto V
	}
	c = -1
	goto b
av:
	c = -1
	goto b
W:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bB = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, q, bA, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		goto aw
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bE = m.T0[f].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, R, bD, q, b)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		e = R
		goto X
	}
	c = -1
	goto b
aw:
	c = -1
	goto b
Y:
	aF = d
	goto Z
aa:
	if d != 0 {
		goto ax
	}
	aG = base.B2i32(e != 0)
ay:
	B = aG
	goto k
ax:
	aG = -1
	goto ay
ab:
	z = -1
	goto ac
e:
	B = A
	goto k
ad:
	aI = 1
	goto ae
q:
	A = aI
	goto e
af:
	B = 0
	goto k
ah:
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bM = m.T0[f].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, g, g, bL, b)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		goto az
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bP = m.T0[f].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, Q, bO, g, b)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP != 0 {
		h = d
		goto ai
	}
	c = -1
	goto b
az:
	c = -1
	goto b
aj:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bU = m.T0[f].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, q, q, bT, b)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 0 {
		goto aA
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bX = m.T0[f].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, R, bW, q, b)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX != 0 {
		i = e
		goto ak
	}
	c = -1
	goto b
aA:
	c = -1
	goto b
al:
	aP = h
	goto am
an:
	if h != 0 {
		goto aB
	}
	aQ = base.B2i32(i != 0)
aC:
	E = aQ
	goto l
aB:
	aQ = -1
	goto aC
ao:
	C = -1
	goto ap
f:
	E = D
	goto l
aq:
	aS = 1
	goto ar
r:
	D = aS
	goto f
as:
	E = 0
	goto l
au:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aZ != 0 {
		goto aD
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a0 = b3 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a0
	Y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(b4+a0<<2)))
	if uint32(Y) <= uint32(F) {
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = Y - F
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a1 - G
	Z = 1
	aa = (a1 - Z) & 15
	if G&Z == 0 {
		ab = G
		ac = aa
		goto u
	}
	a2 = 1
	a3 = G - a2
	if aa != 0 {
		ab = a3
		ac = aa - a2
		goto u
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b6
	ab = a3
	ac = 15
u:
	if Y == F+Z {
		goto t
	}
	ad = ac
	a4 = ab
aE:
	if ad == 0 {
		goto aF
	}
	ae = ad - 1
aG:
	if ae != 0 {
		goto aH
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ca
	a5 = 15
aI:
	a6 = a4 - 2
	if a6 != 0 {
		ad = a5
		a4 = a6
		goto aE
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	goto s
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aZ - 1
	goto s
aF:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b8
	ae = 15
	goto aG
aH:
	a5 = ae - 1
	goto aI
}
func Fn15204(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, c, i, b, d, D, k, E, F, e, G, o, p, H, I, q int32
	var J, f, K, L, N, O, r, P, Q, R, l, S, T, U, V, n int32
	var s, W, X, t, Y, u, g, v, Z, j, aa, ab, ac, w, ad, x int32
	var ae, af, h, ag, ah, ai, aj, ak, y, z, al, A, am, an, ao, ap int32
	var B, aq int32
	var ar, as, at int64
	_ = af
	C = m.G0
	c = C - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	i = m.G0
	b = i + -64
	m.G0 = b
	d = c + 8
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	k = Fn15829(m, D, 10)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	e = Fn15854(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	if e != 0 {
		goto e
	}
	p = o
f:
	if p == 0 {
		goto g
	}
	f = Fn15853(m, e, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if f != 0 {
		goto h
	}
i:
	O = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	ar = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	at = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 9357320
	r = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	Q = P & 254
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	l = Fn15835(m, R, 20, i+-36, i+-32, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	if l != 0 {
		goto j
	}
	t = f
k:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if Y&1 != 0 {
		goto l
	}
	u = 524556
m:
	g = t
	v = u
n:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if g == 0 {
		goto b
	}
	if Z != 0 {
		goto b
	}
	j = 0
	if e == j {
		h = j
		goto c
	}
	if g <= 0 {
		h = j
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = Fn16109(m, aa)
	a = m.M
	if ab == 0 {
		h = j
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	w = Fn16529(m, ac, g-1)
	a = m.M
	if w != 0 {
		goto o
	}
	x = 0
p:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = Fn16109(m, ae)
	a = m.M
	h = x
c:
	Fn15026(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn15027(m, 8983933, 420, 8742131)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = Fn15831(m, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	y = 9140878
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if h != 0 {
		goto q
	}
	z = y
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	Fn15028(m, 59, v, 9234101, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = 9858
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if A != 0 {
		goto s
	}
t:
	an = Fn15829(m, l0, 10)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn16304(m, an, 9844, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if B != 0 {
		goto u
	}
d:
	m.G0 = c + 32
	return
a:
	return
e:
	p = k
	goto f
g:
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8983933, 363, 8742131)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 59, 524550, q, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
h:
	L = Fn16310(m, k, 0, f, 9357320, i+-4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		g = f
		v = 524557
		goto n
	}
	goto i
j:
	if f == 0 {
		goto v
	}
	n = f
	s = l
w:
	W = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn16311(m, k, W, n, 9357320, s, 9842, 9843)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = n
	goto k
v:
	T = Fn15853(m, e, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n = T
	s = V
	goto w
l:
	u = 524557
	goto m
o:
	ad = Fn16529(m, w, 0)
	a = m.M
	x = ad
	goto p
q:
	z = h
	goto r
s:
	Fn16304(m, A, 9844, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto t
u:
	Fn16294(m, B)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn16234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, e, z, f, c, A, B, C, q, D, E, F, r, G, H int32
	var I, s, t, J, K, u, L, N, i, v, b, O, P, Q, w, R int32
	var S, T, U, V, W, X, d, Y, Z, aa, ab, ac, ad, ae, g, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, x, ap, aq, ar, j, k, l int32
	var as, at, y, au, av, aw, ax, n, h, ay, az, aA, aB, aC, aD int32
	_, _ = U, Z
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == o {
		goto g
	}
h:
	if l2 != 0 {
		goto i
	}
	f = 149
j:
	if f == -1 {
		goto k
	}
	v = 0
	b = Fn16252(m, v, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if b == 0 {
		goto l
	}
	S = Fn16277(m, b, 26)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto m
	}
	U = Fn15030(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn16136(m, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = Fn15145(m, 0, W, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn15031(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if d != 0 {
		goto n
	}
	ad = Fn15576(m, f, l3, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	g = ad
o:
	if g == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	Fn14239(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = g
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	Fn14151(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	x = Fn16237(m, g, 23542668, l4, -1, l1, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = x
	if x != 0 {
		goto q
	}
	j = 131
	k = d
	l = 103
b:
	Fn15026(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn15027(m, 8987604, j, 8420487)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	y = 0
	Fn15028(m, 35, l, y, y)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn16253(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn15124(m, k)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	n = 0
c:
	h = n
r:
	if h == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = Fn16524(m, ay, h)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto d
	}
	return 1
e:
	return 0
g:
	e = Fn16511(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if e == 0 {
		goto e
	}
	goto h
a:
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 10284
	goto t
d:
	if p == 0 {
		goto u
	}
v:
	Fn16253(m, h)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto e
i:
	f = l2
	goto j
k:
	c = Fn14198(m, 23543288)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		goto w
	}
	E = Fn16134(m, 21)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	r = Fn14153(m, 4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	if r == 0 {
		goto x
	}
	H = Fn14159(m, l1, 23542668, c+20)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		i = c
		goto f
	}
	s = 64
	t = 100
y:
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8987604, s, 8997414)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 35, t, u, u)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn16253(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = 0
f:
	h = i
	goto r
w:
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8987604, 54, 8997414)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 35, 524301, q, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = 0
	goto f
x:
	s = 59
	t = 524301
	goto y
l:
	Fn15026(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15027(m, 8987604, 104, 8420487)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 35, 524301, w, w)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = 0
	goto c
q:
	Fn15124(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	n = b
	goto c
m:
	j = 108
	k = o
	l = 120
	goto b
n:
	ab = Fn14641(m, d, l3, -1, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = ab
	goto o
p:
	j = 123
	k = d
	l = 524301
	goto b
u:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn16515(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto v
}
func Fn16481(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ak = Fn14458(m, l1, l1, d, aj, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	u = ak
b:
	return u
d:
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8987127, 172, 8419294)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 3, 107, w, w)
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
	ac = Fn14466(m, l1, l1, d, x, l2)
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
func Fn16591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, D, c, E, w, i, k, F, G, H, l, I, J, x, K, y int32
	var L, j, f, N, O, P, Q, R, S, g, T, U, V, b, z, n int32
	var W, o, X, Y, Z, p, d, aa, ab, s, t, A, ac, ad, ae, af int32
	var ag, B, q, ah, ai, u, v, C, aj, ak, al, am, an, r, ao, ap int32
	var h, aq int32
	_, _ = U, ab
	e = Fn15906(m, 24, 8988820, 947)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e != 0 {
		goto l
	}
m:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	w = E
o:
	if w <= 0 {
		goto f
	}
	i = 0
p:
	k = 0
	if c == k {
		l = k
		goto c
	}
	if i < 0 {
		l = k
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F <= i {
		l = k
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G+i<<2)))
	l = H
c:
	I = Fn16592(m, l0, l, e, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto q
	}
	Fn16545(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(f)+80))
	O = Fn16109(m, N)
	a = m.M
	if O == 0 {
		h = j
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if P != 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = S
s:
	if g == 0 {
		goto t
	}
	V = m.G0
	b = V - 384
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = l1
	switch l1 - 1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	d = 0
g:
	m.G0 = b + 384
	aa = *(*int32)(unsafe.Add(a, uint32(f)+80))
	ab = Fn16109(m, aa)
	a = m.M
	if d == 0 {
		h = j
		goto b
	}
	switch l1 - 1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
		h = j
	}
b:
	return h
a:
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto m
f:
	Fn16545(m, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	return 0
n:
	w = -1
	goto o
q:
	x = i + 1
	if c == 0 {
		goto y
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	y = K
z:
	if x < y {
		i = x
		goto p
	}
	goto f
y:
	y = -1
	goto z
r:
	Q = Fn16929(m, f, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = Q
	goto s
t:
	T = *(*int32)(unsafe.Add(a, uint32(f)+80))
	U = Fn16109(m, T)
	a = m.M
	return 0
h:
	z = 0
	n = Fn16523(m, g, b+376, z)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if n == -1 {
		d = z
		goto g
	}
	o = 0
	if g == o {
		p = o
		goto d
	}
	if n < 0 {
		p = o
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if X <= n {
		p = o
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+n<<2)))
	p = Z
d:
	d = p
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = b + 8
	goto h
u:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = b + 152
	goto h
x:
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = 0
	if l3 == v {
		r = v
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(u)+68))
	*(*int32)(unsafe.Add(a, uint32(u)+68)) = C + 1
	if base.B2i32(0 < C) == 0 {
		r = v
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch aj - 1 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	r = 1
i:
	if r == 0 {
		h = j
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn17040(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	h = r
	goto b
w:
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = 0
	if l3 == t {
		q = t
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(s)+112))
	*(*int32)(unsafe.Add(a, uint32(s)+112)) = A + 1
	if base.B2i32(0 < A) == 0 {
		q = t
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch ac - 1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = s
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = B
	q = B
j:
	if q == 0 {
		h = j
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn17095(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	return q
D:
	af = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Fn17040(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto k
C:
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Fn17095(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto k
B:
	am = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Fn17040(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
A:
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Fn17095(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn16904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, I, b, k, J, K, L, l, j, n, N, f, O, t, P, Q int32
	var u, R, S, v, T, U, V, W, X, w, Y, Z, x, aa, ab, y int32
	var ac, i, ad, z, A, g, ae, af, o, ag, ah, ai, d, aj, ak, al int32
	var am, an, p, B, ao, q, ap, C, D, E, F, aq, ar, G, as, e int32
	var h, at, H, r, c int32
	s = 0
	I = m.G0
	b = I - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	if l3&196608 == s {
		goto e
	}
	if l1 != 0 {
		goto i
	}
	k = 0
	if l2 == k {
		l = k
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if J <= k {
		l = k
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K+0)))
	l = L
g:
	if l == 0 {
		goto j
	}
	j = l
	n = 1
k:
	N = *(*int32)(unsafe.Add(a, uint32(j)+44))
	f = Fn17072(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if l2 != 0 {
		goto l
	}
	t = 57
	if f == 0 {
		c = t
		goto b
	}
	P = Fn15679(m, f, 9129200)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		c = t
		goto b
	}
	u = 58
	R = Fn15683(m, f, b+16, 80, b+12)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		c = u
		goto b
	}
	v = Fn16145(m, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if v == 415 {
		goto m
	}
	if v != 715 {
		c = u
		goto b
	}
	if l3&131072 != 0 {
		goto e
	}
	c = 60
b:
	m.G0 = b + 96
	return c
c:
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l3 == at {
		goto n
	}
	H = 61
o:
	if e == 60 {
		goto p
	}
	r = e
q:
	if l0 == 0 {
		c = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h - base.B2i32(h != 0)&base.B2i32(uint32(e-59) < 2)
	c = r
	goto b
e:
	c = 0
	goto b
h:
	if l2 == 0 {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = ad
s:
	if n < z {
		goto t
	}
	D = j
	E = n
	F = f
u:
	aq = Fn17101(m, D)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	G = Fn16905(m, F, aq, b+8)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if G != 0 {
		e = G
		h = E
		goto c
	}
	goto e
d:
	e = i
	h = 0
	goto c
v:
	w = 57
	if f == 0 {
		i = w
		goto d
	}
	Y = Fn15679(m, f, 9129200)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		i = w
		goto d
	}
	x = 58
	aa = Fn15683(m, f, b+16, 80, b+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		i = x
		goto d
	}
	y = Fn16145(m, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if y != 415 {
		goto w
	}
	if l3&65536 != 0 {
		goto h
	}
x:
	i = 60
	goto d
y:
	W = Fn16944(m, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 2 {
		goto z
	}
	i = 57
	goto d
l:
	U = Fn16944(m, j)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 2 {
		goto v
	}
	e = 56
	h = 0
	goto c
m:
	if l3&65536 != 0 {
		goto e
	}
	c = 60
	goto b
j:
	if l2 != 0 {
		goto y
	}
	c = 57
	goto b
i:
	j = l1
	n = 0
	goto k
a:
	return 0
z:
	e = 56
	h = s
	goto c
w:
	if y != 715 {
		i = x
		goto d
	}
	if l3&131072 == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3 & -65537
	goto h
r:
	z = -1
	goto s
t:
	A = j
	g = n
A:
	ae = Fn17101(m, A)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	o = 0
	if l2 == o {
		d = o
		goto f
	}
	if g < 0 {
		d = o
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ag <= g {
		d = o
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+g<<2)))
	d = ai
f:
	aj = Fn16944(m, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 2 {
		goto B
	}
	if d != 0 {
		goto C
	}
	p = 0
D:
	B = Fn16905(m, p, ae, b+8)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if B != 0 {
		e = B
		h = g
		goto c
	}
	q = g + 1
	if l2 == 0 {
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = ap
F:
	if q < C {
		A = d
		g = q
		goto A
	}
	D = d
	E = q
	F = p
	goto u
B:
	e = 56
	h = g
	goto c
C:
	al = *(*int32)(unsafe.Add(a, uint32(d)+44))
	am = Fn17072(m, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	p = am
	goto D
E:
	C = -1
	goto F
n:
	H = 60
	goto o
p:
	r = H
	goto q
}
func Fn17542(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, v, h, w, i, e, x, y, z, f, j, A, B, C, D, E int32
	var F, G, H, I, J, K, L, k, N, g, l, n, o, O, P, p int32
	var d, Q, Z, aa, ab, q, R, S, c, ac, r, s, T, b, t, ad int32
	var ae, af, U, V, W, ag, X, Y int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = 4
	w = (u ^ int32(uint32(v)>>(uint(h)%32))) & 252645135
	i = w<<(uint(h)%32) ^ v
	e = 18
	x = -859045888
	y = (i<<(uint(e)%32) ^ i) & x
	z = int32(uint32(y)>>(uint(e)%32)) | y ^ i
	f = 1
	j = u ^ w
	A = (j<<(uint(e)%32) ^ j) & x
	B = int32(uint32(A)>>(uint(e)%32)) | A ^ j
	C = 1431655765
	D = (int32(uint32(z)>>(uint(f)%32)) ^ B) & C
	E = D ^ B
	F = 8
	G = D<<(uint(f)%32) ^ z
	H = (int32(uint32(E)>>(uint(F)%32)) ^ G) & 16711935
	I = H ^ G
	J = H<<(uint(F)%32) ^ E
	K = (int32(uint32(I)>>(uint(f)%32)) ^ J) & C
	L = K ^ J
	k = K<<(uint(f)%32) ^ I
	N = 16
	g = l1
	l = int32(uint32(L)>>(uint(h)%32))&251658240 | k&65280 | k<<(uint(N)%32)&16711680 | int32(uint32(k)>>(uint(N)%32))&255
	n = L
	o = 0
	for {
		O = 1
		P = O << (uint(o) % 32) & 33027
		if P != 0 {
			p = O
		} else {
			p = 2
		}
		d = int32(uint32(l) >> (uint(p) % 32))
		Q = 2
		Z = *(*int32)(unsafe.Add(a, uint32((int32(uint32(d)>>7)&3|int32(uint32(d)>>8)&60)<<(uint(Q)%32))+uint32(_consts[76])))
		aa = *(*int32)(unsafe.Add(a, uint32(d&63<<(uint(Q)%32))+uint32(_consts[77])))
		ab = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d)>>13)&252)+uint32(_consts[78])))
		if P != 0 {
			q = 27
		} else {
			q = 26
		}
		R = int32(int64(d) | int64(l<<(uint(q)%32)))
		S = 48
		c = 2
		ac = *(*int32)(unsafe.Add(a, uint32((int32(uint32(d)>>21)&15|int32(uint32(R)>>22)&S)<<(uint(c)%32))+uint32(_consts[79])))
		r = Z | aa | ab | ac
		s = 16
		T = 268435455
		b = int32(uint32(n&T) >> (uint(p) % 32))
		t = 6
		ad = *(*int32)(unsafe.Add(a, uint32((int32(uint32(b)>>(uint(t)%32))&3|int32(uint32(b)>>7)&60)<<(uint(c)%32))+uint32(_consts[80])))
		ae = *(*int32)(unsafe.Add(a, uint32(b&63<<(uint(c)%32))+uint32(_consts[81])))
		af = *(*int32)(unsafe.Add(a, uint32((int32(uint32(b)>>13)&15|int32(uint32(b)>>14)&S)<<(uint(c)%32))+uint32(_consts[82])))
		U = int32(int64(b) | int64(n<<(uint(q)%32)))
		V = 20
		W = 1
		ag = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(V)%32))&224|(int32(uint32(b)>>(uint(V)%32))&W|int32(uint32(b)>>21)&t)<<(uint(c)%32))+uint32(_consts[83])))
		X = ad | ae | af | ag
		*(*int32)(unsafe.Add(a, uint32(g))) = base.I32_rotl(r<<(uint(s)%32), c) | X&65535<<(uint(c)%32)
		*(*int32)(unsafe.Add(a, uint32(g+4))) = (r&67043328|int32(uint32(X)>>(uint(s)%32)))<<(uint(t)%32) | int32(uint32(r)>>26)
		Y = o + W
		if Y != s {
			g = g + 8
			l = R & T
			n = U
			o = Y
			continue
		}
		break
		break
	}
	return
}
func Fn18757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var B, b, q, i, k, c, C, D, r, o, s, E, F, t, G, H int32
	var I, J, K, L, u, v, g, p, l, w, x, n, N, O, P, Q int32
	var h, R, j, y, z, S, A, T, U, V, W, X, Y, d, e, f int32
	var Z, aa int32
	B = m.G0
	b = B - 768
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = *(*int32)(unsafe.Add(a, uint32(i)+24))
	c = *(*int32)(unsafe.Add(a, uint32(i)+28))
	C = Fn18765(m, l2, l3, b+400, 132, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto e
	}
	r = k << 1
	if q == 0 {
		g = c
		p = r
		goto c
	}
	o = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(s)+8))
	F = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = Fn14891(m, E, F, 4, b+544, 133, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if t == 0 {
		goto f
	}
	if t != k {
		goto g
	}
	K = Fn18765(m, l4, l5, b+400+c, 132-c, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto h
	}
	u = c
i:
	v = 0
	d = v
	e = v
	f = u
b:
	Fn15911(m, b+400, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn15498(m, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.G0 = b + 768
	return d
c:
	if 399 < uint32(p) {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+24))
	w = 0
	x = base.B2i32(l == w)
	if x == w {
		goto k
	}
l:
	if x == 0 {
		goto m
	}
n:
	if q == 0 {
		goto d
	}
	if k == 0 {
		goto d
	}
	base.MemoryCopy(m, b+r, b+544, k)
d:
	n = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	O = *(*int32)(unsafe.Add(a, uint32(i)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = Fn15797(m, N, O, P, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if h == 0 {
		goto o
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if 64 < uint32(j) {
		d = n
		e = h
		f = g
		goto b
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	z = 8
	S = y<<(uint(z)%32) | int32(uint32(y&65280)>>(uint(z)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+766)) = uint16(S)
	A = 0
	T = Fn15795(m, h, b+688, j, A, A, 23686584, b+766, 2, 8720739, b+400, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto p
	}
	W = Fn15796(m, h, l1, j, b+688, j, 23686584, b+766, 2, 8483598, b, p)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15911(m, b+688, j)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if W == 0 {
		d = n
		e = h
		f = g
		goto b
	}
	d = 1
	e = h
	f = g
	goto b
h:
	g = c << 1
	p = k * 3
	goto c
a:
	return 0
e:
	u = 0
	goto i
f:
	d = 0
	e = o
	f = c
	goto b
g:
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8981671, 587, 8483562)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15028(m, 57, 158, 8409825, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = 0
	e = o
	f = c
	goto b
j:
	d = 0
	e = 0
	f = g
	goto b
k:
	base.MemoryCopy(m, b, l6, l)
	goto l
m:
	base.MemoryCopy(m, l+b, l7, l)
	goto n
o:
	d = n
	e = 0
	f = g
	goto b
p:
	Fn15911(m, b+688, j)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = n
	e = h
	f = g
	goto b
}
func Fn20514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, b, G, t, u, e, k, H, v, w, I, x, J, K, l, L int32
	var c, y, n, g, h, N, O, P, Q, o, R, S, T, U, p, q int32
	var i, V, W, z, j, A, r, d, B, X, Y, C, f, D, Z, aa int32
	var ab, ac, ad, s, ae int32
	var E int64
	_ = aa
	F = m.G0
	b = F - 48
	m.G0 = b
	if l1 != 0 {
		goto h
	}
	t = 0
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 == 0 {
		goto c
	}
	if l3 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if k == 139 {
		goto d
	}
	if k == 176 {
		goto j
	}
	v = k
k:
	w = v & 255
	if w != 177 {
		goto l
	}
	x = l3
m:
	J = *(*int32)(unsafe.Add(a, uint32(x)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	l = K
n:
	if l == e {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn19984(m, l0, 8539485, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = l1
b:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if 2 <= uint32(D) {
		goto o
	}
p:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn19924(m, ac, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	s = f
e:
	Fn19925(m, u, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.G0 = b + 48
	return s
h:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = G
	goto i
c:
	if l3 == 0 {
		s = l1
		goto e
	}
	f = l1
	goto b
d:
	if 0 < e {
		goto q
	}
	d = l1
	B = e
r:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if X != 0 {
		f = d
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if Y != 139 {
		f = d
		goto b
	}
	if d == 0 {
		f = d
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+t<<4+8)))
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = l3
	s = d
	goto e
j:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+2)))
	v = H
	goto k
l:
	if w != 139 {
		l = 1
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	x = I
	goto m
a:
	return 0
q:
	c = l1
	y = e
	n = 0
	g = l2 + 4
s:
	h = Fn20664(m, l0, l3, n, y)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if h == 0 {
		j = c
		goto f
	}
	if c == 0 {
		goto t
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o < R {
		goto u
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = Fn20575(m, S, c, h)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	p = T
v:
	if p != 0 {
		i = p
		goto g
	}
	j = 0
f:
	A = n + 1
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if A < r {
		c = j
		y = r
		n = A
		g = g + 4
		goto s
	}
	d = j
	B = r
	goto r
g:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	z = 4
	*(*int32)(unsafe.Add(a, uint32(i+W<<(uint(z)%32)-z))) = V
	j = i
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	q = c + o<<4
	*(*int32)(unsafe.Add(a, uint32(q+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(q+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(q+8))) = h
	i = c
	goto g
t:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = Fn20509(m, O, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = P
	goto v
o:
	Z = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+220)) = uint8(Z)
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 14107
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14108
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	aa = Fn20528(m, b+20, l3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+220)) = uint8(D)
	goto p
}
func Fn20566(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, n, L, N, o, v, p, w, x, O, y, e, P, z, A, f int32
	var B, q, c, r, d, Q, g, R, C, h, S, T, U, V, i, D int32
	var E, s, F, W, j, X, G, Y, k, Z, H, t, I, aa, l, ab int32
	var J, b, K, ac int32
	_ = T
	u = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if L != 0 {
		goto f
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+6)))
	if N&1056 != 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if o == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if v <= 0 {
		goto c
	}
	p = u
h:
	w = o + 8 + p<<4
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if O&3 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)+280))
	if y == 0 {
		goto b
	}
	e = y
i:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if x == P {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z != 0 {
		e = z
		goto i
	}
b:
	A = p + 1
	if A != v {
		p = A
		goto h
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if f == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if B <= 0 {
		goto d
	}
	q = u
	c = B
k:
	r = f + 8 + q*48
	d = *(*int32)(unsafe.Add(a, uint32(n)+280))
	if d == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	g = d
l:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if Q == R {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if C != 0 {
		g = C
		goto l
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(r)+40))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(r)+14)))
	if S&8 == 0 {
		goto n
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i <= 0 {
		b = c
		goto a
	}
	if d == 0 {
		b = c
		goto a
	}
	D = h + 4
	E = 0
	if i != 1 {
		goto o
	}
	I = E
p:
	aa = *(*int32)(unsafe.Add(a, uint32(D+I<<2)))
	l = d
q:
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if aa != ab {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	b = c
a:
	K = q + 1
	if K < b {
		q = K
		c = b
		goto k
	}
d:
	Fn20765(m, l0, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto s
	}
	return 0
f:
	return 2
g:
	return 1
j:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto e
n:
	if h == 0 {
		b = c
		goto a
	}
	T = Fn20528(m, l0, h)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		V = *(*int32)(unsafe.Add(a, uint32(f)))
		b = V
		goto a
	}
s:
	return 0
o:
	s = E
t:
	F = D + s<<2
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	j = d
u:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if W == X {
		goto v
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if G != 0 {
		j = G
		goto u
	}
w:
	Y = *(*int32)(unsafe.Add(a, uint32(F)+4))
	k = d
x:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if Y != Z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
z:
	t = s + 2
	if t != i&2147483646 {
		s = t
		goto t
	}
	if i&1 == 0 {
		b = c
		goto a
	}
	I = t
	goto p
v:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto w
y:
	H = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if H != 0 {
		k = H
		goto x
	}
	goto z
r:
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if J != 0 {
		l = J
		goto q
	}
	b = c
	goto a
}
func Fn20582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = *(*int32)(unsafe.Add(a, _consts[84]))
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
	Fn19984(m, k, 8397351, 0)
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
	J = *(*int32)(unsafe.Add(a, _consts[85]))
	if J != 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, _consts[86]))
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
	H = Fn19943(m, p, 12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = H
	goto m
l:
	K = *(*int32)(unsafe.Add(a, _consts[87]))
	q = m.T0[K].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[88]))
	if uint32(N) <= 11 {
		goto n
	}
o:
	s = *(*int64)(unsafe.Add(a, _consts[89]))
	if s <= 0 {
		goto c
	}
	t = base.I64_extend_i32_s(q)
	u = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	if s-t <= u {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = 0
c:
	O = *(*int32)(unsafe.Add(a, _consts[86]))
	e = m.T0[O].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[92]))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[90]))
	f = R + T
	*(*int32)(unsafe.Add(a, _consts[90])) = f
	U = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(U) < uint32(f) {
		goto q
	}
r:
	V = 25704452
	W = *(*int32)(unsafe.Add(a, _consts[94]))
	g = W + 1
	*(*int32)(unsafe.Add(a, _consts[94])) = g
	X = *(*int32)(unsafe.Add(a, _consts[95]))
	if uint32(g) <= uint32(X) {
		c = e
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = g
	c = e
	goto e
n:
	*(*int32)(unsafe.Add(a, _consts[88])) = 12
	goto o
p:
	*(*int32)(unsafe.Add(a, _consts[91])) = 1
	v = *(*int64)(unsafe.Add(a, _consts[96]))
	if v == 0 {
		goto c
	}
	if v-t <= u {
		goto b
	}
	goto c
q:
	*(*int32)(unsafe.Add(a, _consts[93])) = f
	goto r
}
func Fn20875(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Z = Fn19936(m, j)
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
	l = Fn19948(m, 8773011, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if l == 0 {
		goto l
	}
	I = Fn20188(m, l, d+24)
	a = m.M
	J = *(*int32)(unsafe.Add(a, _consts[85]))
	if J != 0 {
		goto m
	}
n:
	S = *(*int32)(unsafe.Add(a, _consts[97]))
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
	E = Fn20109(m, B, f+8, C, D)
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
	Fn20064(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
m:
	K = *(*int32)(unsafe.Add(a, _consts[92]))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 25704416
	P = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = P - L
	Q = 25704452
	R = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = R - 1
	goto n
o:
	Fn19989(m, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn20969(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Z = Fn20964(m, l0, l1, l2, b+32)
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
	Fn20062(m, l0, b|p, o-p, p, -1)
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
	Fn20965(m, c)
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
	Fn20062(m, l0, b, o, 1, -1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21122(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	a := m.M
	var w, e, x, c, o, y, d, z, A, B, C, p, q, D, r, E int32
	var F, G, H, I, J, K, L, N, O, P, Q, i, R, S, f, T int32
	var U, V, g, W, X, s, t, h, Y, j, Z, aa, ab, ac, ad, ae int32
	var af, ag, b, k, ah, u, ai, l, aj, ak, al, am, an, n, ao, ap int32
	var aq int32
	var ar, as, v int64
	_, _, _, _, _ = I, K, ac, af, ap
	w = m.G0
	e = w - 16
	m.G0 = e
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if x != 0 {
		goto b
	}
	c = l0 + 56
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto g
	}
	i = o
h:
	R = Fn20092(m, i, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+100))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if T&144 != 0 {
		goto i
	}
	V = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(V)
	*(*int64)(unsafe.Add(a, uint32(f))) = l1
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	W = Fn20092(m, g, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if l2 == 0 {
		goto c
	}
	if W != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+100))
	t = 0
	h = Fn19988(m, s+40, l2, base.I64_extend_i32_s(l3), t, t)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+84)))
	*(*uint8)(unsafe.Add(a, uint32(s)+58)) = uint8(Z)
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = h
	Fn19992(m, j, h)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = Fn19983(m, ab, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = Fn19972(m, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	as = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 0 < as {
		goto k
	}
l:
	u = Fn19982(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(aj)
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	ak = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(ak)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	if u == l {
		goto m
	}
e:
	am = Fn19983(m, k, u)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	n = am
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ap = Fn20092(m, ao, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	return
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = ar
	d = Fn19948(m, 9248289, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if A == 0 {
		goto n
	}
	if d == 0 {
		goto b
	}
o:
	E = *(*int32)(unsafe.Add(a, _consts[85]))
	if E != 0 {
		goto p
	}
q:
	N = *(*int32)(unsafe.Add(a, _consts[97]))
	m.T0[N].(func(*base.Module, int32))(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	i = Q
	goto h
a:
	return
n:
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	p = 0
	q = Fn19971(m, C, d, -1, 133, p, c, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if q == 1 {
		goto r
	}
	r = q
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = r
	goto o
r:
	r = 11
	goto s
p:
	F = *(*int32)(unsafe.Add(a, _consts[92]))
	G = m.T0[F].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 25704416
	J = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = J - G
	K = 25704452
	L = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = L - 1
	goto q
i:
	Fn19987(m, f, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
j:
	n = 0
	goto f
k:
	Fn19981(m, k, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto l
m:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if al == 0 {
		n = 0
		goto f
	}
	goto e
	goto e
}
func Fn21202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, c, i, j, E, k, F, l, e, h, n, o, G, H, I, J int32
	var K, L, N, O, P, Q, R, f, p, q, S, T, b, U, r, V int32
	var s, W, X, t, g, u, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, v, ak, w, x int32
	var al, y, z, A, B, d, C int64
	_, _, _, _ = L, O, ae, ag
	D = m.G0
	c = D - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = int64(*(*int32)(unsafe.Add(a, uint32(i)+8)))
	y = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	z = al - y
	j = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	A = base.I64_extend_i32_s(j)
	if z < A {
		goto c
	}
	B = A
d:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if F&2 != 0 {
		goto e
	}
	l = k
f:
	e = 0
	h = base.I32_wrap_i64(B)
	n = j
	o = E + base.I32_wrap_i64(y)
	d = base.I64_extend_i32_s(k)
g:
	m.T0[l3].(func(*base.Module, int32, int32, int32, int32))(m, l0, l2, o, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if e != 0 {
		goto h
	}
i:
	f = n - h
	if f <= 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p == 0 {
		goto j
	}
	C = int64(*(*uint32)(unsafe.Add(a, uint32(p))))
	b = Fn21160(m, l0, d+C<<37+1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r <= 3 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	t = W<<8 | X
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	g = t
l:
	if base.B2i32(g <= r)&base.B2i32(4 <= g) != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C<<37 + d + 1
	Fn21098(m, u, 9282223, c+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[85]))
	if aa != 0 {
		goto n
	}
o:
	ai = *(*int32)(unsafe.Add(a, _consts[97]))
	m.T0[ai].(func(*base.Module, int32))(m, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
c:
	B = z
	goto d
e:
	l = -1
	goto f
a:
	return
h:
	H = *(*int32)(unsafe.Add(a, _consts[85]))
	if H != 0 {
		goto p
	}
q:
	Q = *(*int32)(unsafe.Add(a, _consts[97]))
	m.T0[Q].(func(*base.Module, int32))(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto i
p:
	I = *(*int32)(unsafe.Add(a, _consts[92]))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 25704416
	N = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = N - J
	O = 25704452
	P = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = P - 1
	goto q
m:
	v = g - 4
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == base.I64_extend_i32_s(l) {
		goto r
	}
	w = b
s:
	if uint32(f) < uint32(v) {
		goto t
	}
	x = v
u:
	e = w
	h = x
	n = f
	o = ak + 4
	d = d + 1
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	Fn21098(m, q, 9282192, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
k:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = V
	goto l
n:
	ab = *(*int32)(unsafe.Add(a, _consts[92]))
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 25704416
	af = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = af - ac
	ag = 25704452
	ah = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = ah - 1
	goto o
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = b
	w = 0
	goto s
t:
	x = f
	goto u
}
func Fn21610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, _consts[98]))
	u = *(*int32)(unsafe.Add(a, _consts[99]))
	v = *(*int32)(unsafe.Add(a, _consts[100]))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 23807984
	g = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	x = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g + x
	y = *(*int32)(unsafe.Add(a, _consts[101]))
	if uint32(y) < uint32(l1) {
		goto d
	}
	k = l0
	e = l1
	l = g
e:
	N = *(*int32)(unsafe.Add(a, _consts[102]))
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
	R = *(*int32)(unsafe.Add(a, _consts[102]))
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
	ae = *(*int32)(unsafe.Add(a, _consts[101]))
	if uint32(ae) <= uint32(e) {
		goto h
	}
	q = e
i:
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, _consts[103]))
	m.T0[ag].(func(*base.Module, int32, int32, int32))(m, af, 23804868, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = *(*int32)(unsafe.Add(a, _consts[103]))
	m.T0[aj].(func(*base.Module, int32, int32, int32))(m, ai, 23804869, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	r = q + 1
	al = *(*int32)(unsafe.Add(a, _consts[101]))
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
	aE = *(*int32)(unsafe.Add(a, _consts[104]))
	m.T0[aE].(func(*base.Module, int32))(m, c)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		return 0
	}
a:
	return 0
c:
	am = *(*int32)(unsafe.Add(a, _consts[104]))
	m.T0[am].(func(*base.Module, int32))(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = 0
	goto b
d:
	z = *(*int32)(unsafe.Add(a, _consts[102]))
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
	D = *(*int32)(unsafe.Add(a, _consts[103]))
	m.T0[D].(func(*base.Module, int32, int32, int32))(m, C, l0, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, _consts[99]))
	j = F + G
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[I].(func(*base.Module, int32, int32))(m, j, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, _consts[98]))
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
	X = *(*int32)(unsafe.Add(a, _consts[103]))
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
	ac = *(*int32)(unsafe.Add(a, _consts[103]))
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
func Fn22081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var B, b, C, g, D, n, o, E, F, G, p, q, r, c, h, H int32
	var i, I, J, j, K, s, k, t, u, v, L, l, w, x, d, e int32
	var f, y, z, N, O, P, A, Q int32
	_ = E
	B = m.G0
	b = B - 1104
	m.G0 = b
	if l6 == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	g = *(*int32)(unsafe.Add(a, uint32(C)+36))
	if g == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+360))
	if D == 0 {
		goto a
	}
	if 1 < uint32(l0) {
		goto a
	}
	n = l1 - 768
	if 5 <= uint32(n) {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[106])))
	p = G
k:
	if l1 == 0 {
		goto d
	}
	if 4294967293 < uint32(l2-258) {
		goto d
	}
	q = 9357320
	r = l1 >> 8
	if r != 3 {
		c = q
		goto e
	}
	if l2 == 0 {
		c = q
		goto e
	}
	switch l2 - 20 {
	case 0:
		h = 8607928
		goto f
	case 1:
		i = 8449304
		goto g
	case 2:
		k = 8842862
		goto h
	case 3:
		goto l
	default:
		c = 8641334
	}
e:
	switch l2 - 20 {
	case 0:
		h = c
		goto f
	case 1:
		i = c
		goto g
	default:
		k = c
	}
h:
	if l4 == 0 {
		goto m
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	u = 8641338
	if r != 3 {
		l = u
		goto i
	}
	v = (t + 2) & 255
	if 69 < uint32(v) {
		l = u
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[107])))
	l = L
i:
	w = t
	x = l
n:
	d = k
	e = w
	f = x
b:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if l0 != 0 {
		goto o
	}
	y = 9074952
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	z = b + 48
	N = Fn21683(m, z, 1024, 9339132, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	Fn21513(m, g, 0, z, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
d:
	if l0 == 1 {
		goto q
	}
	A = 5
r:
	Fn21513(m, g, A, l3, l4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
a:
	m.G0 = b + 1104
	return
j:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	o = 32
	E = Fn21683(m, b+1072, o, 9229253, b+o)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		p = b + 1072
		goto k
	}
c:
	return
l:
	k = 8998024
	goto h
g:
	if uint32(l4) < 2 {
		goto s
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	j = I | J<<8
	if uint32(j&255) <= 121 {
		goto t
	}
	s = 8641315
u:
	d = i
	e = j
	f = s
	goto b
f:
	if l4 != 0 {
		H = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
		d = h
		e = H
		f = 8972074
		goto b
	}
	d = h
	e = 0
	f = 8849431
	goto b
s:
	d = i
	e = 0
	f = 8849431
	goto b
t:
	K = *(*int32)(unsafe.Add(a, uint32(j&127<<2)+uint32(_consts[108])))
	s = K
	goto u
m:
	w = 0
	x = 8849431
	goto n
o:
	y = 9020265
	goto p
q:
	A = 6
	goto r
}
func Fn22136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, c, d, B, p, C, j, k, l, q, r, s, n, t, o, D int32
	var e, E, u, F, G, H, I, v, J, K, f, L, w, N, O, g int32
	var P, x, Q, R, S, h, T, y, U, V, i, W, z, X, Y, b int32
	A = m.G0
	c = A - 80
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if d != 0 {
		goto f
	}
	if l2 == 0 {
		goto c
	}
	if l3 == 0 {
		goto c
	}
	H = Fn28008(m, l2, 0, l3)
	a = m.M
	if H != 0 {
		goto g
	}
	v = Fn22180(m, l2, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = v
	if v == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	if K == 1 {
		goto i
	}
	g = 0
	if l0 == g {
		b = g
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if P&8 == 0 {
		b = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if x != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	Fn21517(m, l0, 8557958, c+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	b = g
a:
	m.G0 = c + 80
	return b
f:
	if l3 == 0 {
		goto l
	}
	p = 35
	if l2 == 0 {
		b = p
		goto a
	}
	C = Fn28022(m, d)
	a = m.M
	if C == l3 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d
	Fn21514(m, l0, 9221996, c - -64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	b = p
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	Fn21514(m, l0, 9221832, c+32)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		b = 35
		goto a
	}
b:
	return 0
o:
	e = 0
	if l0 == e {
		b = e
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if E&8 == 0 {
		b = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if u != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	Fn21517(m, l0, 9265456, c+48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	b = e
	goto a
m:
	j = 0
	if l3 == j {
		o = j
		goto d
	}
	k = d
	l = l2
	q = l3
r:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if r == s {
		goto s
	}
	o = r - s
d:
	if o == 0 {
		goto o
	}
	goto n
s:
	n = 1
	t = q - n
	if t != 0 {
		k = k + n
		l = l + n
		q = t
		goto r
	}
	o = j
	goto d
p:
	F = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if F <= 0 {
		b = e
		goto a
	}
	goto q
c:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	if S == 1 {
		goto t
	}
	i = 0
	if l0 == i {
		b = i
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if W&8 == 0 {
		b = i
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if z != 0 {
		goto u
	}
e:
	Fn21517(m, l0, 9217840, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	b = i
	goto a
g:
	Fn21514(m, l0, 9221929, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	b = 35
	goto a
h:
	b = 27
	goto a
i:
	f = 0
	if l0 == f {
		b = f
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if L&8 == 0 {
		b = f
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if w != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	Fn21517(m, l0, 9226543, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	b = f
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if N <= 0 {
		b = f
		goto a
	}
	goto w
j:
	Q = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if Q <= 0 {
		b = g
		goto a
	}
	goto k
t:
	h = 0
	if l0 == h {
		b = h
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if T&8 == 0 {
		b = h
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if y != 0 {
		goto x
	}
y:
	Fn21517(m, l0, 9220069, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	b = h
	goto a
x:
	U = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if U <= 0 {
		b = h
		goto a
	}
	goto y
u:
	X = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if X <= 0 {
		b = i
		goto a
	}
	goto e
	goto e
}
func Fn22603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var P, Q, R, o, S, T, h, b, c, p, q, r, s, t, u, v int32
	var i, j, U, k, w, x, y, z, A, B, C, D, d, E, e, l int32
	var f, V, F, g, G, W, H, I, X, J, n, Y, K, L, N, O int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	P = m.G0
	m.G0 = P - 32
	Q = m.G0
	if Q < 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	h = int32(int64(R)+int64(o<<(uint(S+(T^-1))%32))) & 65535
	*(*int32)(unsafe.Add(a, uint32(l4))) = h
	b = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	c = l5 - o
	if c == 0 {
		goto b
	}
	p = c & 3
	if p != 0 {
		goto d
	}
	z = l2
	A = h
	B = l4
	C = c
e:
	if uint32(l5-2) < 3 {
		goto b
	}
	D = A
	d = 0
	E = C
f:
	e = B + d
	l = 4
	f = z + d
	V = *(*int32)(unsafe.Add(a, uint32(f+l)))
	F = V + D
	g = 65535
	*(*int32)(unsafe.Add(a, uint32(e+l))) = F & g
	G = 8
	W = *(*int32)(unsafe.Add(a, uint32(f+G)))
	H = W + F
	*(*int32)(unsafe.Add(a, uint32(e+G))) = H & g
	I = 12
	X = *(*int32)(unsafe.Add(a, uint32(f+I)))
	J = X + H
	*(*int32)(unsafe.Add(a, uint32(e+I))) = J & g
	n = 16
	Y = *(*int32)(unsafe.Add(a, uint32(f+n)))
	K = (Y + J) & g
	*(*int32)(unsafe.Add(a, uint32(e+n))) = K
	L = E - l
	if L != 0 {
		D = K
		d = d + n
		E = L
		goto f
	}
b:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	switch N - 1 {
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
	case 6:
		goto m
	default:
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = 16
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	*(*int32)(unsafe.Add(a, uint32(Z)+28)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	*(*int32)(unsafe.Add(a, uint32(ad)+36)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	m.T0[ag].(func(*base.Module, int32))(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto n
	}
a:
	ai = m.G0
	m.G0 = ai + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = l2
	r = h
	s = l4
	t = p
	u = c
o:
	v = 4
	i = s + v
	j = q + v
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	k = (U + r) & 65535
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	w = 1
	x = u - w
	y = t - w
	if y != 0 {
		q = j
		r = k
		s = i
		t = y
		u = x
		goto o
	}
	z = j
	A = k
	B = i
	C = x
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15237
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15236
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15235
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15234
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15233
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15232
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15231
	goto a
n:
	return
}
func Fn22614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var P, Q, R, o, S, T, h, b, c, p, q, r, s, t, u, v int32
	var i, j, U, k, w, x, y, z, A, B, C, D, d, E, e, l int32
	var f, V, F, g, G, W, H, I, X, J, n, Y, K, L, N, O int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	P = m.G0
	m.G0 = P - 32
	Q = m.G0
	if Q < 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	h = int32(int64(R)+int64(o<<(uint(S+(T^-1))%32))) & 65535
	*(*int32)(unsafe.Add(a, uint32(l4))) = h
	b = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	c = l5 - o
	if c == 0 {
		goto b
	}
	p = c & 3
	if p != 0 {
		goto d
	}
	z = l2
	A = h
	B = l4
	C = c
e:
	if uint32(l5-2) < 3 {
		goto b
	}
	D = A
	d = 0
	E = C
f:
	e = B + d
	l = 4
	f = z + d
	V = *(*int32)(unsafe.Add(a, uint32(f+l)))
	F = V + D
	g = 65535
	*(*int32)(unsafe.Add(a, uint32(e+l))) = F & g
	G = 8
	W = *(*int32)(unsafe.Add(a, uint32(f+G)))
	H = W + F
	*(*int32)(unsafe.Add(a, uint32(e+G))) = H & g
	I = 12
	X = *(*int32)(unsafe.Add(a, uint32(f+I)))
	J = X + H
	*(*int32)(unsafe.Add(a, uint32(e+I))) = J & g
	n = 16
	Y = *(*int32)(unsafe.Add(a, uint32(f+n)))
	K = (Y + J) & g
	*(*int32)(unsafe.Add(a, uint32(e+n))) = K
	L = E - l
	if L != 0 {
		D = K
		d = d + n
		E = L
		goto f
	}
b:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	switch N - 1 {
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
	case 6:
		goto m
	default:
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = 16
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	*(*int32)(unsafe.Add(a, uint32(Z)+28)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	*(*int32)(unsafe.Add(a, uint32(ad)+36)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	m.T0[ag].(func(*base.Module, int32))(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto n
	}
a:
	ai = m.G0
	m.G0 = ai + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = l2
	r = h
	s = l4
	t = p
	u = c
o:
	v = 4
	i = s + v
	j = q + v
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	k = (U + r) & 65535
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	w = 1
	x = u - w
	y = t - w
	if y != 0 {
		q = j
		r = k
		s = i
		t = y
		u = x
		goto o
	}
	z = j
	A = k
	B = i
	C = x
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15248
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15247
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15246
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15245
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15244
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15243
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15242
	goto a
n:
	return
}
func Fn22618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var P, Q, R, o, S, T, h, b, c, p, q, r, s, t, u, v int32
	var i, j, U, k, w, x, y, z, A, B, C, D, d, E, e, l int32
	var f, V, F, g, G, W, H, I, X, J, n, Y, K, L, N, O int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	P = m.G0
	m.G0 = P - 32
	Q = m.G0
	if Q < 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	h = int32(int64(R)+int64(o<<(uint(S+(T^-1))%32))) & 65535
	*(*int32)(unsafe.Add(a, uint32(l4))) = h
	b = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	c = l5 - o
	if c == 0 {
		goto b
	}
	p = c & 3
	if p != 0 {
		goto d
	}
	z = l2
	A = h
	B = l4
	C = c
e:
	if uint32(l5-2) < 3 {
		goto b
	}
	D = A
	d = 0
	E = C
f:
	e = B + d
	l = 4
	f = z + d
	V = *(*int32)(unsafe.Add(a, uint32(f+l)))
	F = V + D
	g = 65535
	*(*int32)(unsafe.Add(a, uint32(e+l))) = F & g
	G = 8
	W = *(*int32)(unsafe.Add(a, uint32(f+G)))
	H = W + F
	*(*int32)(unsafe.Add(a, uint32(e+G))) = H & g
	I = 12
	X = *(*int32)(unsafe.Add(a, uint32(f+I)))
	J = X + H
	*(*int32)(unsafe.Add(a, uint32(e+I))) = J & g
	n = 16
	Y = *(*int32)(unsafe.Add(a, uint32(f+n)))
	K = (Y + J) & g
	*(*int32)(unsafe.Add(a, uint32(e+n))) = K
	L = E - l
	if L != 0 {
		D = K
		d = d + n
		E = L
		goto f
	}
b:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	switch N - 1 {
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
	case 6:
		goto m
	default:
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = 16
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	*(*int32)(unsafe.Add(a, uint32(Z)+28)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	*(*int32)(unsafe.Add(a, uint32(ad)+36)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	m.T0[ag].(func(*base.Module, int32))(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto n
	}
a:
	ai = m.G0
	m.G0 = ai + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = l2
	r = h
	s = l4
	t = p
	u = c
o:
	v = 4
	i = s + v
	j = q + v
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	k = (U + r) & 65535
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	w = 1
	x = u - w
	y = t - w
	if y != 0 {
		q = j
		r = k
		s = i
		t = y
		u = x
		goto o
	}
	z = j
	A = k
	B = i
	C = x
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15259
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15258
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15257
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15256
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15255
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15254
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15253
	goto a
n:
	return
}
func Fn22668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, j, ag, v, ah, w, ai, x, aj, y, z, b, d, A, B, C int32
	var D, E, F, e, f, g, k, l, G, H, n, ak, h, I, al, J int32
	var o, am, an, K, ao, ap, L, N, c, aq, ar, O, as, p, q, r int32
	var at, i, P, au, Q, av, aw, ax, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, s, ay, ac, ad, az, aA, ae, aB, t, aC, af, aD, aE int32
	var aF, aG, aH int32
	u = 2
	j = l2 << (uint(u) % 32)
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(j+ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(ah+j)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(ai+j)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	y = *(*int32)(unsafe.Add(a, uint32(aj&3<<(uint(u)%32))+uint32(_consts[109])))
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	A = *(*int32)(unsafe.Add(a, uint32(d)+52))
	B = *(*int32)(unsafe.Add(a, uint32(d)+48))
	C = *(*int32)(unsafe.Add(a, uint32(d)+44))
	D = *(*int32)(unsafe.Add(a, uint32(d)+40))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	F = int32(uint32(E) >> 1)
	if F != 0 {
		e = x
		f = y
		g = z
		k = v
		l = w
		G = F
		for {
			H = 255
			n = f & H
			ak = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
			h = 2
			I = ak << (uint(h) % 32)
			al = *(*int32)(unsafe.Add(a, uint32(C+I)))
			J = b + al
			o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
			am = int32(*(*uint8)(unsafe.Add(a, uint32(n+(J+o)))))
			an = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			K = an << (uint(h) % 32)
			ao = *(*int32)(unsafe.Add(a, uint32(B+K)))
			ap = *(*int32)(unsafe.Add(a, uint32(I+A)))
			L = 16
			N = b + (ao+ap)>>(uint(L)%32)
			c = 1
			aq = int32(*(*uint8)(unsafe.Add(a, uint32(N+o+int32(uint32(n)>>(uint(c)%32))))))
			ar = *(*int32)(unsafe.Add(a, uint32(K+D)))
			O = b + ar
			as = int32(*(*uint8)(unsafe.Add(a, uint32(O+o+n))))
			p = int32(*(*uint8)(unsafe.Add(a, uint32(e+c))))
			q = 8
			r = int32(uint32(f)>>(uint(q)%32)) & H
			at = int32(*(*uint8)(unsafe.Add(a, uint32(N+p+int32(uint32(r)>>(uint(c)%32))))))
			i = 3
			P = 2016
			au = int32(*(*uint8)(unsafe.Add(a, uint32(p+O+r))))
			Q = 63488
			av = int32(*(*uint8)(unsafe.Add(a, uint32(p+J+r))))
			aw = at<<(uint(i)%32)&P | au<<(uint(q)%32)&Q | int32(uint32(av)>>(uint(i)%32))
			*(*uint16)(unsafe.Add(a, uint32(g+h))) = uint16(aw)
			ax = aq<<(uint(i)%32)&P | as<<(uint(q)%32)&Q | int32(uint32(am)>>(uint(i)%32))
			*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ax)
			R = e + h
			S = g + 4
			T = base.I32_rotl(f, L)
			U = k + c
			V = l + c
			W = G - c
			if W != 0 {
				e = R
				f = T
				g = S
				k = U
				l = V
				G = W
				continue
			}
			break
			break
		}
		X = R
		Y = T
		Z = S
		aa = U
		ab = V
	} else {
		X = x
		Y = y
		Z = z
		aa = v
		ab = w
	}
	if E&1 != 0 {
		s = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
		ay = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
		ac = 2
		ad = ay << (uint(ac) % 32)
		az = *(*int32)(unsafe.Add(a, uint32(B+ad)))
		aA = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
		ae = aA << (uint(ac) % 32)
		aB = *(*int32)(unsafe.Add(a, uint32(A+ae)))
		t = Y & 255
		aC = int32(*(*uint8)(unsafe.Add(a, uint32(s+(b+(az+aB)>>16)+int32(uint32(t)>>1)))))
		af = 3
		aD = *(*int32)(unsafe.Add(a, uint32(ad+D)))
		aE = int32(*(*uint8)(unsafe.Add(a, uint32(b+aD+s+t))))
		aF = *(*int32)(unsafe.Add(a, uint32(ae+C)))
		aG = int32(*(*uint8)(unsafe.Add(a, uint32(b+aF+s+t))))
		aH = aC<<(uint(af)%32)&2016 | aE<<8&63488 | int32(uint32(aG)>>(uint(af)%32))
		*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(aH)
	} else {
	}
	return
}
func Fn22722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, l, w, g, x, n, o, y, h, i, z, ad, A, p, ae, af int32
	var B, C, ag, D, E, q, j, F, b, d, G, ah, ai, H, I, aj int32
	var J, ak, r, al, am, an, s, K, L, t, e, f, N, O, u, ao int32
	var c, P, ap, Q, R, S, aq, k, ar, as, T, at, au, U, av, aw int32
	var ax, V, W, X, Y, Z, ay, aa, ab, az, ac int32
	v = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if l <= v {
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(l3)))
		g = *(*int32)(unsafe.Add(a, uint32(l1)+40))
		x = g - 2
		if x == 0 {
			n = l2
			o = w
			y = l
			for {
				h = *(*int32)(unsafe.Add(a, uint32(o)))
				i = *(*int32)(unsafe.Add(a, uint32(n)))
				z = int32(*(*int16)(unsafe.Add(a, uint32(i))))
				*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(z)
				ad = int32(*(*int16)(unsafe.Add(a, uint32(i)+2)))
				A = 3
				p = 2
				ae = int32(uint32(ad+z*A+p) >> (uint(p) % 32))
				*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(ae)
				af = int32(*(*int16)(unsafe.Add(a, uint32(i))))
				B = int32(*(*int16)(unsafe.Add(a, uint32(i)+2)))
				*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(B)
				C = 1
				ag = int32(uint32(af+B*A+C) >> (uint(p) % 32))
				*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(ag)
				D = 4
				E = y - C
				if E != 0 {
					n = n + D
					o = o + D
					y = E
					continue
				}
				break
				break
			}
		} else {
			q = v
			for {
				j = 2
				F = q << (uint(j) % 32)
				b = *(*int32)(unsafe.Add(a, uint32(w+F)))
				d = *(*int32)(unsafe.Add(a, uint32(F+l2)))
				G = int32(*(*int16)(unsafe.Add(a, uint32(d))))
				*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(G)
				ah = int32(*(*int16)(unsafe.Add(a, uint32(d)+2)))
				ai = int32(uint32(ah+G*3+j) >> (uint(j) % 32))
				*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(ai)
				H = b + 4
				I = d + j
				if g&1 == 0 {
					s = H
					K = b
					L = x
					t = I
				} else {
					aj = int32(*(*int16)(unsafe.Add(a, uint32(d)+2)))
					J = aj * 3
					ak = int32(*(*int16)(unsafe.Add(a, uint32(d))))
					r = 2
					al = int32(uint32(J+ak+1) >> (uint(r) % 32))
					*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(al)
					am = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
					an = int32(uint32(J+am+r) >> (uint(r) % 32))
					*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(an)
					s = b + 8
					K = H
					L = g - 3
					t = d + 4
				}
				if g != 3 {
					e = t - 2
					f = s - 8
					N = K
					O = L
					for {
						u = f + 8
						ao = int32(*(*int16)(unsafe.Add(a, uint32(e))))
						c = 2
						P = e + c
						ap = int32(*(*int16)(unsafe.Add(a, uint32(P))))
						Q = 3
						R = ap * Q
						S = 1
						aq = int32(uint32(ao+R+S) >> (uint(c) % 32))
						*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(aq)
						k = e + 4
						ar = int32(*(*int16)(unsafe.Add(a, uint32(k))))
						as = int32(uint32(R+ar+c) >> (uint(c) % 32))
						*(*uint16)(unsafe.Add(a, uint32(N)+6)) = uint16(as)
						T = f + 12
						at = int32(*(*int16)(unsafe.Add(a, uint32(P))))
						au = int32(*(*int16)(unsafe.Add(a, uint32(k))))
						U = au * Q
						av = int32(uint32(at+U+S) >> (uint(c) % 32))
						*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(av)
						aw = int32(*(*int16)(unsafe.Add(a, uint32(e+6))))
						ax = int32(uint32(U+aw+c) >> (uint(c) % 32))
						*(*uint16)(unsafe.Add(a, uint32(f+14))) = uint16(ax)
						V = O - c
						if V != 0 {
							e = k
							f = u
							N = T
							O = V
							continue
						}
						break
						break
					}
					W = e + 6
					X = f + 16
					Y = k
					Z = u
				} else {
					W = t
					X = s
					Y = I
					Z = b
				}
				ay = int32(*(*int16)(unsafe.Add(a, uint32(Y))))
				aa = int32(*(*int16)(unsafe.Add(a, uint32(W))))
				ab = 1
				az = int32(uint32(ay+aa*3+ab) >> 2)
				*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(az)
				*(*uint16)(unsafe.Add(a, uint32(Z)+10)) = uint16(aa)
				ac = q + ab
				if ac != l {
					q = ac
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, l, w, g, x, n, o, y, h, i, z, ad, A, p, ae, af int32
	var B, C, ag, D, E, q, j, F, b, d, G, ah, ai, H, I, aj int32
	var J, ak, r, al, am, an, s, K, L, t, e, f, N, O, u, ao int32
	var c, P, ap, Q, R, S, aq, k, ar, as, T, at, au, U, av, aw int32
	var ax, V, W, X, Y, Z, ay, aa, ab, az, ac int32
	v = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if l <= v {
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(l3)))
		g = *(*int32)(unsafe.Add(a, uint32(l1)+40))
		x = g - 2
		if x == 0 {
			n = l2
			o = w
			y = l
			for {
				h = *(*int32)(unsafe.Add(a, uint32(o)))
				i = *(*int32)(unsafe.Add(a, uint32(n)))
				z = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
				*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(z)
				ad = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
				A = 3
				p = 2
				ae = int32(uint32(ad+z*A+p) >> (uint(p) % 32))
				*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(ae)
				af = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
				B = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
				*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(B)
				C = 1
				ag = int32(uint32(af+B*A+C) >> (uint(p) % 32))
				*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(ag)
				D = 4
				E = y - C
				if E != 0 {
					n = n + D
					o = o + D
					y = E
					continue
				}
				break
				break
			}
		} else {
			q = v
			for {
				j = 2
				F = q << (uint(j) % 32)
				b = *(*int32)(unsafe.Add(a, uint32(w+F)))
				d = *(*int32)(unsafe.Add(a, uint32(F+l2)))
				G = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
				*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(G)
				ah = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
				ai = int32(uint32(ah+G*3+j) >> (uint(j) % 32))
				*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(ai)
				H = b + 4
				I = d + j
				if g&1 == 0 {
					s = H
					K = b
					L = x
					t = I
				} else {
					aj = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
					J = aj * 3
					ak = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
					r = 2
					al = int32(uint32(J+ak+1) >> (uint(r) % 32))
					*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(al)
					am = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
					an = int32(uint32(J+am+r) >> (uint(r) % 32))
					*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(an)
					s = b + 8
					K = H
					L = g - 3
					t = d + 4
				}
				if g != 3 {
					e = t - 2
					f = s - 8
					N = K
					O = L
					for {
						u = f + 8
						ao = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
						c = 2
						P = e + c
						ap = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
						Q = 3
						R = ap * Q
						S = 1
						aq = int32(uint32(ao+R+S) >> (uint(c) % 32))
						*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(aq)
						k = e + 4
						ar = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
						as = int32(uint32(R+ar+c) >> (uint(c) % 32))
						*(*uint16)(unsafe.Add(a, uint32(N)+6)) = uint16(as)
						T = f + 12
						at = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
						au = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
						U = au * Q
						av = int32(uint32(at+U+S) >> (uint(c) % 32))
						*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(av)
						aw = int32(*(*uint16)(unsafe.Add(a, uint32(e+6))))
						ax = int32(uint32(U+aw+c) >> (uint(c) % 32))
						*(*uint16)(unsafe.Add(a, uint32(f+14))) = uint16(ax)
						V = O - c
						if V != 0 {
							e = k
							f = u
							N = T
							O = V
							continue
						}
						break
						break
					}
					W = e + 6
					X = f + 16
					Y = k
					Z = u
				} else {
					W = t
					X = s
					Y = I
					Z = b
				}
				ay = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
				aa = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
				ab = 1
				az = int32(uint32(ay+aa*3+ab) >> 2)
				*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(az)
				*(*uint16)(unsafe.Add(a, uint32(Z)+10)) = uint16(aa)
				ac = q + ab
				if ac != l {
					q = ac
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn23641(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, B, C, D, u, E, F, G, H, I, j, v, h int32
	var w, x, c, J, K, L, d, k, N, O, l, n, P, o, Q, R int32
	var S, e, T, U, p, i, V, W, X, f, q, Y, Z, r, s, aa int32
	var t, ab, ac, ad, g, ae, af int32
	var ag, ah int64
	_, _, _, _, _, _ = C, F, K, T, W, ae
	y = m.G0
	b = y - 16
	m.G0 = b
	z = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if A&1 != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = H + I
	v = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if j < v {
		goto h
	}
	h = v
i:
	w = u + j
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if x < w {
		goto j
	}
	c = x
k:
	if c <= 0 {
		goto l
	}
	d = c - 1
	k = c<<2 - 4
m:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	l = N + O
	n = d - l
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if P == 1 {
		goto n
	}
	if 15 < uint32(n) {
		e = 0
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	e = base.I32_wrap_i64(int64(uint64(ag)>>(uint(base.I64_extend_i32_u(k-l<<2))%64))) & 15
b:
	T = Fn26725(m, l0, base.I32_extend8_s(e)+48)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	p = 1
	if p < d+p {
		d = d - p
		k = k - 4
		goto m
	}
	i = -1
o:
	if h < 0 {
		goto p
	}
q:
	if i < h {
		goto d
	}
	f = i
	q = i << 2
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	r = Y + Z
	s = f - r
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if aa == 1 {
		goto s
	}
	if 15 < uint32(s) {
		g = 0
		goto c
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	g = base.I32_wrap_i64(int64(uint64(ah)>>(uint(base.I64_extend_i32_u(q-r<<2))%64))) & 15
c:
	ae = Fn26725(m, l0, base.I32_extend8_s(g)+48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if h < f {
		f = f - 1
		q = q - 4
		goto r
	}
d:
	m.G0 = b + 16
	return
e:
	B = 45
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(B)
	C = Fn26695(m, l0, b+8, 0, 1)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto f
	}
a:
	return
g:
	E = 48
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(E)
	F = Fn26695(m, l0, b+10, 0, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
h:
	h = j
	goto i
j:
	c = w
	goto k
l:
	J = 48
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(J)
	K = Fn26695(m, l0, b+12, 0, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = c - 1
	goto o
n:
	o = 0
	if n < o {
		e = o
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if Q <= n {
		e = o
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R-l+d))))
	e = S
	goto b
p:
	V = 46
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(V)
	W = Fn26695(m, l0, b+14, 0, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto q
s:
	t = 0
	if s < t {
		g = t
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ab <= s {
		g = t
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac-r+f))))
	g = ad
	goto c
}
func Fn23885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ar, b, u, g, v, w, as, at, x, au, y, z, av, aw, A, ax int32
	var B, C, D, E, ay, F, G, H, h, I, az, i, e, j, J, c int32
	var aA, K, f, aB, k, l, L, N, n, O, o, P, Q, R, S, T int32
	var d, U, aC, aD, aE, V, aF, aG, aH, p, W, X, Y, q, r, Z int32
	var aa, aI, ab, ac, ad, aJ, aK, ae, af, aL, aM, ag, ah, ai, aN, s int32
	var aj, ak, aO, al, aP, aQ, t, aR, am, an, aS, aT, ao, aU, ap, aq int32
	_, _, _, _, _, _, _ = av, aC, aF, aJ, aL, aP, aS
	ar = m.G0
	b = ar - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	v = g >> 5
	if g < 0 {
		goto d
	}
	w = v
e:
	if w == 0 {
		goto f
	}
	B = g
	C = u
	D = v
g:
	E = 1
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if B < 0 {
		goto h
	}
	G = D
i:
	if G == 1 {
		goto j
	}
	aE = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(aE)
	V = 0
	aF = Fn26711(m, l1, l2, V, b+14, V, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if p < 0 {
		goto k
	}
	W = p >> 5
l:
	if 0 < W {
		goto m
	}
	ak = E
n:
	aO = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(aO)
	al = 0
	aP = Fn26711(m, l1, l2+ak, al, b+14, al, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
c:
	ao = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.G0 = b + 16
	if ao < 0 {
		goto o
	}
	ap = ao >> 5
p:
	if F < 0 {
		goto q
	}
	aq = F >> 5
r:
	return ap - aq
d:
	w = u
	goto e
f:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if as&1 != 0 {
		goto s
	}
t:
	x = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if y < x {
		goto u
	}
	z = y >> 5
v:
	av = Fn26711(m, l0, x, z, 23914250, 0, -1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	A = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = A
	C = ax
	D = A >> 5
	goto g
s:
	at = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(at)
	goto t
u:
	z = au
	goto v
a:
	return 0
w:
	t = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	am = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if am < t {
		goto x
	}
	an = am >> 5
y:
	aS = Fn26751(m, l1, l2, t, l0, t, an)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto c
h:
	G = C
	goto i
j:
	H = 0
	h = 1
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if I&h != 0 {
		d = 255
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = base.I32_extend16_s(I)
	if i < 0 {
		goto z
	}
	e = i >> 5
A:
	if H < e {
		goto B
	}
	j = e
C:
	J = e - j
	if h < J {
		goto D
	}
	c = J
E:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = 23914246
	f = Fn26959(m, 23914246)
	a = m.M
	aB = base.B2i32(c < f)
	k = base.B2i32(f < c) - aB
	if c < f {
		goto F
	}
	l = f
G:
	if l <= 0 {
		d = k
		goto b
	}
	if i&2 != 0 {
		goto H
	}
	L = aA
I:
	N = j<<1 + L
	if N == K {
		d = k
		goto b
	}
	n = N
	O = l + 1
	o = K
J:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if P == Q {
		goto K
	}
	d = int32(uint32(P-Q)>>15) | 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23914246
	if base.I32_extend8_s(d) != 0 {
		goto w
	}
	U = 0
	aC = Fn26711(m, l1, l2, U, 23914254, U, -1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23914254
	goto c
z:
	e = az
	goto A
B:
	j = H
	goto C
D:
	c = h
	goto E
F:
	l = c
	goto G
H:
	L = l0 + 6
	goto I
K:
	R = 2
	S = 1
	T = O - S
	if S < T {
		n = n + R
		O = T
		o = o + R
		goto J
	}
	d = k
	goto b
k:
	W = aH
	goto l
m:
	X = 0
	Y = p
	q = E
	r = X
	Z = X
L:
	aa = l2 + q
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Y&2 != 0 {
		goto M
	}
	ab = aI
N:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab+r))))
	if ac == 39 {
		goto O
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(ac)
	ae = 1
	af = 0
	aL = Fn26711(m, l1, aa, af, b+14, af, ae)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ag = ae
P:
	ah = ag + q
	ai = Z + 1
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if s < 0 {
		goto Q
	}
	aj = s >> 5
R:
	if ai < aj {
		Y = s
		q = ah
		r = r + 2
		Z = ai
		goto L
	}
	ak = ah
	goto n
M:
	ab = l0 + 6
	goto N
O:
	ad = 0
	aJ = Fn26711(m, l1, aa, ad, 23914254, ad, -1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23914254
	ag = 2
	goto P
Q:
	aj = aN
	goto R
x:
	an = aR
	goto y
o:
	ap = aU
	goto p
q:
	aq = ay
	goto r
}
func Fn23890(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ah = Fn26703(m, b+28, 0, e+12, ag-H)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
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
	ap = Fn26959(m, t)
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
	ar = Fn25470(m, b+168, d, b+164)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn26714(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	aw = Fn26714(m, b+28)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 23910404
	ay = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn23635(m, c, b+8, b+28)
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
	aE = Fn23597(m, c)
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
	aW = Fn23597(m, c)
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
	aL = Fn25788(m, aK, L, b+104)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aN = Fn25788(m, aM, L, b+128)
	a = m.M
	if (aL|aN)&255 != 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = Fn25788(m, aO, aP, z+12)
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
	Fn25474(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn24585(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, J, K, L, w, n, h, o, N, O, P, p, x, c, Q, y int32
	var q, r, s, R, z, d, S, T, U, V, W, X, Y, Z, A, i int32
	var b, j, k, B, aa, ab, C, D, E, ac, F, ad, f, g, ae, af int32
	var G, ag, l, ah, ai, aj, e, t, ak, al, am, an, ao, H, ap, aq int32
	var ar, u, I, as, at, au int32
	v = 0
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v < J {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if l1 == L {
		u = l1
		goto g
	}
	w = -1
	n = int32(uint32(l1) >> 16)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(h)+68))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	if uint32(n) < uint32(N) {
		i = w
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+72))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(o+O<<1-2))))
	if uint32(P) <= uint32(n) {
		i = w
		goto b
	}
	p = o + 4
	x = v
h:
	c = x + 1
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if uint32(Q) <= uint32(n) {
		p = p + 2
		x = c
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+64))
	q = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if 0 < q {
		goto i
	}
j:
	d = y + q<<1
	S = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if c == S {
		b = 4096
		goto a
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if c == T {
		b = 4097
		goto a
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(d+4))))
	if c == U {
		b = 4098
		goto a
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d+6))))
	if c == V {
		b = 4099
		goto a
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(d+8))))
	if c == W {
		b = 4100
		goto a
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(d+10))))
	if c == X {
		b = 4101
		goto a
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d+12))))
	if c == Y {
		b = 4102
		goto a
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(d+14))))
	if Z == c {
		goto k
	}
	A = -1
l:
	i = A
b:
	b = i
a:
	if uint32(b-4100) <= 4294967291 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = 0
	if b < k {
		f = k
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if b < B {
		goto n
	}
	if b&2147483640 != 4096 {
		f = k
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)+64))
	C = 1
	D = ab + B<<(uint(C)%32) + b<<(uint(C)%32) + -8192
o:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if E == 0 {
		f = k
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)+68))
	F = 1
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac+E<<(uint(F)%32))+2)))
	f = ad<<16 - F
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if f == ae {
		u = f
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if af < 2 {
		goto p
	}
	G = Fn25472(m, 824)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	if G == 0 {
		goto q
	}
	l = Fn24348(m, G, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	Fn26018(m, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	aj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aj + 1
	e = l
r:
	t = b - 4096
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	am = *(*int32)(unsafe.Add(a, uint32(al)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	if an <= 0 {
		goto s
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ap {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ar = Fn24366(m, aq, e, e+56)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ar
	u = f
g:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = *(*int32)(unsafe.Add(a, uint32(as)+20))
	au = *(*int32)(unsafe.Add(a, uint32(at)+20))
	if au == u {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = I | 256
f:
	return
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return
i:
	r = y
	s = 0
u:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if R == c {
		i = s
		goto b
	}
	z = s + 1
	if q != z {
		r = r + 2
		s = z
		goto u
	}
	goto j
k:
	A = 4103
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
n:
	aa = *(*int32)(unsafe.Add(a, uint32(j)+64))
	D = aa + b<<1
	goto o
p:
	e = g
	goto r
d:
	return
v:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H | t<<4
	goto e
s:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	H = ao & -113
	if uint32(t) < 4 {
		goto v
	}
	if t != -1 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H | am&112
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = I & -257
	return
}
func Fn24897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = Fn26701(m, g, aj, -1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn24875(m, d, s, l1, z, l3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn26714(m, z)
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
	f = Fn25472(m, 8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if f == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 23941792
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	d = f
	goto o
a:
	return 0
p:
	u = Fn26701(m, g, t, -1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < P {
		goto c
	}
	b = Fn25472(m, 76)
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
	ah = Fn26714(m, u)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto q
g:
	Fn27072(m, y, b, l3)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
e:
	ad = Fn26714(m, v)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn24939(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
t:
	x = Fn25472(m, 24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if x == 0 {
		goto u
	}
	h = Fn27066(m, x, 16993, 0, l3)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24309316
	v = b + 4
	S = Fn26708(m, v, u, 0)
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
func Fn25433(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, G, H, n, o, p, q, I, J, K, L, N, e, O, c int32
	var P, Q, R, r, s, S, h, t, T, f, U, d, V, W, X, i int32
	var u, v, w, j, x, k, Y, y, Z, aa, l, z, A, ab, B, ac int32
	var C, g, ad, ae, af, D, ag, ah, ai, aj, ak, E, al, am int32
	var an int64
	F = m.G0
	b = F - 16
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < G {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if n < o {
		goto e
	}
	p = n
f:
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if q == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn26061(m, I, q, 8, 17440, J, 0, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < L {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = *(*int32)(unsafe.Add(a, uint32(O)))
	if 0 <= c {
		goto h
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e-c))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e+(c^-1)))))
	r = Q | R<<8
	s = 1 - c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e + s
	S = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if S < 2 {
		goto c
	}
	h = 8
	t = 1
j:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(U+h)))
	if 0 <= d {
		goto k
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f-d))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f+(d^-1)))))
	i = W | X<<8
	u = 1 - d
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = f + u
	v = b + 8
	w = 0
	j = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if j != i {
		l = w
		goto d
	}
	if j == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	k = j - 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x+k))))
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(y+k))))
	if Y != Z {
		l = w
		goto d
	}
	aa = Fn28009(m, x, y, k)
	a = m.M
	l = base.B2i32(aa == 0)
d:
	z = l
n:
	if z != 0 {
		goto o
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	A = t + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if A < ab {
		h = h + 8
		t = A
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	B = 1024
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	if C <= B {
		goto p
	}
	g = C
q:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ad < g {
		goto r
	}
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn26041(m, l1, 0, ah, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
a:
	m.G0 = b + 16
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ak <= 0 {
		goto t
	}
u:
	return
e:
	p = H
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8
	goto a
b:
	return
h:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e+c))))
	r = P
	s = c + 1
	goto i
k:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f+d))))
	i = V
	u = d + 1
	goto l
m:
	z = 1
	goto n
p:
	g = B
	goto q
r:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn25474(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	D = Fn25472(m, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = D
	if D != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+28)) = g
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto a
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0))) = al + (am - E)
	goto u
}
func Fn26203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, E, b, F, n, o, i, G, H, I, e, p, J, K, q, L int32
	var N, j, r, s, t, u, f, O, P, v, w, x, Q, R, y, z int32
	var k, l, c, g, A, B, C, D, h int32
	var S, T, U int64
	d = 0
	E = m.G0
	b = E - 2064
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+2052)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+2056)) = l1
	if l5 == d {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < F {
		h = d
		goto c
	}
	if l0 == 0 {
		goto a
	}
	if l2 < 0 {
		goto a
	}
	n = 0
	if base.B2i32(l1 == n)&base.B2i32(l2 != n) != 0 {
		goto a
	}
	if l4 < -1 {
		goto a
	}
	if l3 != 0 {
		goto e
	}
	if l4 == 0 {
		goto e
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	h = d
c:
	m.G0 = b + 2064
	return h
g:
	h = d
	goto c
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o != 17890 {
		goto h
	}
i:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e
	*(*uint8)(unsafe.Add(a, uint32(l0)+65)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+254)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+62)) = uint8(e)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = J
	K = *(*int32)(unsafe.Add(a, uint32(p)+20))
	q = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if q != 0 {
		goto j
	}
k:
	if l4 == -1 {
		goto l
	}
	j = l4
m:
	if j <= 0 {
		goto n
	}
	r = l3 + j
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = 0
	if l2 != 0 {
		goto o
	}
	f = d
p:
	Fn26202(m, l0, b+2056, l1+f<<1, b+2052, r, b+2060)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+2056))
	v = (P - l1) >> 1
	w = *(*int32)(unsafe.Add(a, uint32(b)+2060))
	if w == 15 {
		goto q
	}
	k = v
	l = w
r:
	if l <= 0 {
		c = k
		g = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = l
	c = k
	g = f
f:
	if l5 == 0 {
		goto b
	}
	if c < 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < A {
		goto b
	}
	if c < g {
		goto s
	}
	if g == c {
		goto t
	}
	C = 15
u:
	D = C
v:
	*(*int32)(unsafe.Add(a, uint32(l5))) = D
b:
	h = c
	goto c
h:
	S = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = i
	G = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	T = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, H, b, i, i, 3, b+2060)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto i
	}
d:
	return 0
j:
	m.T0[q].(func(*base.Module, int32, int32))(m, l0, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	goto k
l:
	N = Fn28022(m, l3)
	a = m.M
	j = N
	goto m
n:
	c = 0
	g = l2
	goto f
o:
	if 2147483648 < uint32(l1) {
		goto w
	}
	s = l1 + 2147483647
x:
	t = int32(uint32(s-l1) >> 1)
	if uint32(l2) < uint32(t) {
		goto y
	}
	u = t
z:
	f = u
	goto p
w:
	s = -1
	goto x
y:
	u = l2
	goto z
q:
	x = v
A:
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+2056)) = b
	Fn26202(m, l0, b+2056, b+2048, b+2052, r, b+2060)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+2056))
	y = (R-b)>>1 + x
	z = *(*int32)(unsafe.Add(a, uint32(b)+2060))
	if z == 15 {
		x = y
		goto A
	}
	k = y
	l = z
	goto r
s:
	B = 0
	*(*uint16)(unsafe.Add(a, uint32(l1+c<<1))) = uint16(B)
	if A == -124 {
		D = B
		goto v
	}
	goto b
t:
	C = -124
	goto u
}
func Fn27968(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c - 1 | c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d&8 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = d | 32
		return -1
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + e
	return 0
}
