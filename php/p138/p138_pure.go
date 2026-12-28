//go:build !arm64 && !amd64

package p138

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p137"
	"unsafe"
)

func Fn476(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn9560(m, v, 8495965, b)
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
	k = 9201853
h:
	i = Fn539(m, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if i == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = Fn9485(m, n&-8+24)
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
	Q = Fn15513(m, J, K, L, N, O, i, P, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 1 {
		goto j
	}
	p = Fn14949(m)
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
	Fn9438(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = j
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	Fn541(m, i)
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
	Fn9533(m, 1, 8750221, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
e:
	Fn9533(m, 2, 8750005, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
f:
	Fn9533(m, 3, 9211844, 0)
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
	Fn8924(m, l, 2, 8695923, l)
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
	t = Fn14949(m)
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
	r = Fn9514(m, 1, 72)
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
func Fn708(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn9560(m, s, 8709062, b)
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
	c = Fn9493(m, 1, 76)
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
	H = Fn20095(m, D, E+16, F, G|1, c, 364, k, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto f
	}
	Fn9438(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn9622(m, b+32)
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
	Fn9622(m, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
d:
	Fn9622(m, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	Fn11869(m, j, 8915167, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
e:
	Fn9622(m, b+32)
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
	if base.I32_wrap_i64(q) == 25637016 {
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
	l = Fn9469(m)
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
func Fn764(m *base.Module, l0 int32, l1 int32) int32 {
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
	s = Fn9485(m, g)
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
	ab = Fn13281(m, l0, y)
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
	ao = Fn13278(m, l0)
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
	C = Fn13277(m, l0, A, 8, B, 9, 0)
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
	F = Fn13278(m, l0)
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
	K = Fn13277(m, l0, I, 8, J, 9, 0)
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
	c = Fn9486(m, o, N+(b+p))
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
	P = Fn13278(m, l0)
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
	am = Fn13278(m, l0)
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
	ad = Fn13278(m, l0)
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
func Fn839(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, L, b, j, N, d, O, P, k, l, Q, e, f, R, S, n int32
	var o, T, g, p, h, q, r, s, U, V, t, W, u, X, i, v int32
	var w, x, Y, y, Z, aa, ab, z, ac, A, ad, ae, af, ag, ah, B int32
	var ai, aj, ak, al, am, an, C, D, E, F, G, H, I, J, K, ao int32
	c = 0
	L = m.G0
	b = L - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 != 2 {
		goto h
	}
	d = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 6 {
		goto i
	}
	k = 1
	l = Fn9542(m, d, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if l == 0 {
		C = d
		D = k
		goto d
	}
	e = l
j:
	f = l0 - -64
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if R == 6 {
		goto k
	}
	n = 2
	o = Fn9542(m, f, n)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if o == 0 {
		C = f
		D = n
		goto d
	}
	g = o
l:
	p = 25531780
	if j == 2 {
		i = p
		goto b
	}
	h = l0 + 80
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if q != 4 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = t
	u = t
n:
	if 0 <= u {
		i = b + 284
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9533(m, 3, 8958312, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	m.G0 = b + 288
	return
f:
	Fn9525(m, K, I, 0, J, H)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto e
h:
	Fn9524(m, 2, 3)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		H = c
		I = c
		J = 0
		K = 1
		goto f
	}
a:
	return
g:
	H = E
	I = F
	J = G
	K = 9
	goto f
d:
	E = C
	F = D
	G = 4
	goto g
i:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	e = P
	goto j
k:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	g = S
	goto l
b:
	v = 16
	*(*int32)(unsafe.Add(a, _consts[3])) = b + v
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = e + v
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = 0
	Z = Fn905(m, b+280, x, x+Y, y, y, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto o
	}
	z = g + 16
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = 0
	ad = Fn905(m, b+276, z, z+ac, A, A, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+280))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+276))
	B = Fn875(m, ag, ah, w)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = B
	aj = Fn896(m, B, w)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
c:
	Fn890(m, b+280)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn890(m, b+276)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn890(m, b+272)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[3])) = 0
	goto e
q:
	W = *(*int32)(unsafe.Add(a, uint32(b)+284))
	u = W
	goto n
m:
	r = 1
	if q == r {
		goto r
	}
	s = 3
	U = Fn9548(m, h, b+284, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto q
	}
	E = h
	F = s
	G = r
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	i = p
	goto b
o:
	Fn9533(m, 1, 8922241, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
p:
	Fn9533(m, 2, 8922241, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn840(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, L, b, j, N, d, O, P, k, l, Q, e, f, R, S, n int32
	var o, T, g, p, h, q, r, s, U, V, t, W, u, X, i, v int32
	var w, x, Y, y, Z, aa, ab, z, ac, A, ad, ae, af, ag, ah, B int32
	var ai, aj, ak, al, am, an, C, D, E, F, G, H, I, J, K, ao int32
	c = 0
	L = m.G0
	b = L - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 != 2 {
		goto h
	}
	d = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 6 {
		goto i
	}
	k = 1
	l = Fn9542(m, d, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if l == 0 {
		C = d
		D = k
		goto d
	}
	e = l
j:
	f = l0 - -64
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if R == 6 {
		goto k
	}
	n = 2
	o = Fn9542(m, f, n)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if o == 0 {
		C = f
		D = n
		goto d
	}
	g = o
l:
	p = 25531780
	if j == 2 {
		i = p
		goto b
	}
	h = l0 + 80
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if q != 4 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = t
	u = t
n:
	if 0 <= u {
		i = b + 284
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9533(m, 3, 8958312, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	m.G0 = b + 288
	return
f:
	Fn9525(m, K, I, 0, J, H)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto e
h:
	Fn9524(m, 2, 3)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		H = c
		I = c
		J = 0
		K = 1
		goto f
	}
a:
	return
g:
	H = E
	I = F
	J = G
	K = 9
	goto f
d:
	E = C
	F = D
	G = 4
	goto g
i:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	e = P
	goto j
k:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	g = S
	goto l
b:
	v = 16
	*(*int32)(unsafe.Add(a, _consts[3])) = b + v
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = e + v
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = 0
	Z = Fn905(m, b+280, x, x+Y, y, y, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto o
	}
	z = g + 16
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = 0
	ad = Fn905(m, b+276, z, z+ac, A, A, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+280))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+276))
	B = Fn906(m, ag, ah, w)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = B
	aj = Fn896(m, B, w)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
c:
	Fn890(m, b+280)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn890(m, b+276)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn890(m, b+272)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[3])) = 0
	goto e
q:
	W = *(*int32)(unsafe.Add(a, uint32(b)+284))
	u = W
	goto n
m:
	r = 1
	if q == r {
		goto r
	}
	s = 3
	U = Fn9548(m, h, b+284, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto q
	}
	E = h
	F = s
	G = r
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	i = p
	goto b
o:
	Fn9533(m, 1, 8922241, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
p:
	Fn9533(m, 2, 8922241, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn841(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, L, b, j, N, d, O, P, k, l, Q, e, f, R, S, n int32
	var o, T, g, p, h, q, r, s, U, V, t, W, u, X, i, v int32
	var w, x, Y, y, Z, aa, ab, z, ac, A, ad, ae, af, ag, ah, B int32
	var ai, aj, ak, al, am, an, C, D, E, F, G, H, I, J, K, ao int32
	c = 0
	L = m.G0
	b = L - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 != 2 {
		goto h
	}
	d = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 6 {
		goto i
	}
	k = 1
	l = Fn9542(m, d, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if l == 0 {
		C = d
		D = k
		goto d
	}
	e = l
j:
	f = l0 - -64
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if R == 6 {
		goto k
	}
	n = 2
	o = Fn9542(m, f, n)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if o == 0 {
		C = f
		D = n
		goto d
	}
	g = o
l:
	p = 25531780
	if j == 2 {
		i = p
		goto b
	}
	h = l0 + 80
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if q != 4 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = t
	u = t
n:
	if 0 <= u {
		i = b + 284
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9533(m, 3, 8958312, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	m.G0 = b + 288
	return
f:
	Fn9525(m, K, I, 0, J, H)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto e
h:
	Fn9524(m, 2, 3)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		H = c
		I = c
		J = 0
		K = 1
		goto f
	}
a:
	return
g:
	H = E
	I = F
	J = G
	K = 9
	goto f
d:
	E = C
	F = D
	G = 4
	goto g
i:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	e = P
	goto j
k:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	g = S
	goto l
b:
	v = 16
	*(*int32)(unsafe.Add(a, _consts[3])) = b + v
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = e + v
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = 0
	Z = Fn905(m, b+280, x, x+Y, y, y, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto o
	}
	z = g + 16
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = 0
	ad = Fn905(m, b+276, z, z+ac, A, A, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+280))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+276))
	B = Fn899(m, ag, ah, w)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = B
	aj = Fn896(m, B, w)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
c:
	Fn890(m, b+280)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn890(m, b+276)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn890(m, b+272)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[3])) = 0
	goto e
q:
	W = *(*int32)(unsafe.Add(a, uint32(b)+284))
	u = W
	goto n
m:
	r = 1
	if q == r {
		goto r
	}
	s = 3
	U = Fn9548(m, h, b+284, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto q
	}
	E = h
	F = s
	G = r
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	i = p
	goto b
o:
	Fn9533(m, 1, 8922241, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
p:
	Fn9533(m, 2, 8922241, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, e, b, D, j, r, f, c, s, E, g, F, G, H, t, k int32
	var u, v, l, n, I, o, w, J, K, x, y, L, N, O, h, P int32
	var Q, R, z, p, S, d, T, i, A, q, B int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = 0
h:
	b = *(*int32)(unsafe.Add(a, uint32(C)))
	D = m.G0
	j = D - 16
	m.G0 = j
	r = l2 - e
	if r < 0 {
		goto i
	}
	f = r
j:
	c = j + 12
	if c != 0 {
		goto k
	}
l:
	if b == 0 {
		goto c
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = s
	if l1 == s {
		goto c
	}
	if 0 <= f {
		goto m
	}
c:
	if c != 0 {
		goto n
	}
o:
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = -2
a:
	T = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.G0 = j + 16
	if T != 0 {
		goto p
	}
	i = f
q:
	if i < 0 {
		goto r
	}
	q = e + i
	if uint32(q) < uint32(l2) {
		goto s
	}
	B = 0
t:
	if B != 0 {
		e = q
		goto h
	}
	return q
i:
	f = 2147483647
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto l
m:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))))
	if E == 0 {
		goto u
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if F < 0 {
		goto v
	}
	H = Fn27882(m, g)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if H == 0 {
		k = t
		goto d
	}
	Fn27883(m, g)
	a = m.M
	k = t
d:
	if int32(uint32(k)>>5)&1 != 0 {
		goto w
	}
	if f == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = f
	u = b + 4
	v = b + 5012
y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 5000
	l = -2
	n = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if n == 0 {
		d = l
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if I != v {
		d = l
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o != 2 {
		goto z
	}
	J = Fn12121(m, v)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	if J == 0 {
		d = l
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if 4999 < uint32(x) {
		goto f
	}
	y = 5000 - x
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	N = Fn27911(m, u, 1, y, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	if N == y {
		goto A
	}
B:
	if c != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = -6
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2
	goto o
u:
	if c != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = -1
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	goto F
v:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	k = G
	goto d
w:
	if c != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = -6
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(c))) = -6
	goto H
x:
	if c != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 0
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto J
b:
	if c != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	goto a
M:
	if c != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 0
	goto a
z:
	w = 0
	if 4 < uint32(o) {
		d = w
		goto b
	}
	if int32(1)<<(uint(o)%32)&26 == 0 {
		d = w
		goto b
	}
	d = -1
	goto b
e:
	return 0
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if S != 0 {
		goto y
	}
	goto M
A:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if P < 0 {
		goto P
	}
	R = Fn27882(m, h)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if R == 0 {
		p = z
		goto g
	}
	Fn27883(m, h)
	a = m.M
	p = z
g:
	if int32(uint32(p)>>5)&1 == 0 {
		goto f
	}
	goto B
P:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	p = Q
	goto g
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = -6
	goto D
N:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto O
K:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	goto L
p:
	i = -1
	goto q
r:
	if e != 0 {
		goto Q
	}
	A = i
R:
	return A
Q:
	A = e
	goto R
s:
	B = i
	goto t
}
func Fn1255(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, h, e, W, p, X, w, d, Y, Z, aa, ab, i, x, ac, ad int32
	var y, ae, z, af, ag, q, A, ah, b, f, j, k, B, l, C, ai int32
	var aj, D, r, E, ak, s, F, G, t, u, H, al, I, J, am, K int32
	var v, an, L, N, ao, O, ap, n, P, Q, R, aq, ar, o, as, S int32
	var c, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, T, g, U, aE int32
	var aF, aG, aH, aI, aJ int32
	V = m.G0
	h = V - 16
	m.G0 = h
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if W&8 != 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = w - 16
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if Y == 0 {
		goto j
	}
	if e != 0 {
		goto k
	}
	i = 0
l:
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x == 0 {
		goto m
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(x)+24)))
	if ad&65535 == 2 {
		goto n
	}
	y = 25533608
o:
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ae
p:
	af = Fn1492(m, i, e, z)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto b
	}
	q = 0
	if d == q {
		b = q
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if A == 0 {
		b = q
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	b = ah
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e == 0 {
		t = j
		goto e
	}
	if j == 0 {
		t = j
		goto e
	}
	k = j
q:
	B = e
	l = i
r:
	C = 8
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l+C))))
	if ai == C {
		goto s
	}
t:
	F = B - 1
	if F != 0 {
		B = F
		l = l + 16
		goto r
	}
	t = k
e:
	u = t
u:
	H = 7
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = al - 5
	if uint32(I) <= 13 {
		goto v
	}
w:
	am = *(*int32)(unsafe.Add(a, uint32(b)+32))
	K = base.B2i32(am == 0)
x:
	if K != 0 {
		n = H
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if v == 0 {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(v)+4))
	L = an - 5
	if uint32(L) <= 13 {
		goto z
	}
A:
	ao = *(*int32)(unsafe.Add(a, uint32(v)+32))
	O = base.B2i32(ao == 0)
B:
	if O != 0 {
		n = H
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ap != 0 {
		goto C
	}
	n = 8
c:
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if P != 0 {
		goto D
	}
E:
	R = 9908232
F:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	Fn1201(m, n, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	m.G0 = h + 16
	return
i:
	p = 0
	Fn9525(m, 10, e, p, p, p)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto b
	}
a:
	return
j:
	Z = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	Fn11869(m, 0, 9034556, h)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
k:
	i = l0 + 48
	goto l
m:
	ac = *(*int32)(unsafe.Add(a, _consts[11]))
	z = ac
	goto p
n:
	y = 25533656
	goto o
G:
	u = 0
	goto u
H:
	G = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if G != 0 {
		k = G
		goto q
	}
	goto G
s:
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	D = aj - 16
	r = 0
	if D == r {
		s = r
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == 0 {
		s = r
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	s = ak
f:
	if s == k {
		goto H
	}
	goto t
C:
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)+8))
	S = as + 1
	if S == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = S
g:
	c = Fn1486(m, o, f, i, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aw = Fn1487(m, au, f, c, u, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto I
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aD == 11 {
		goto J
	}
	Fn12410(m, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
v:
	J = 1
	if int32(base.Ui32(int32(16035))>>(uint(I)%32))&J != 0 {
		K = J
		goto x
	}
	goto w
y:
	n = 8
	goto c
z:
	N = 1
	if int32(base.Ui32(int32(16035))>>(uint(L)%32))&N != 0 {
		O = N
		goto B
	}
	goto A
D:
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if Q != 0 {
		R = Q
		goto F
	}
	goto E
I:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != ay {
		goto K
	}
L:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn1489(m, aA, c, f, u)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
K:
	Fn12449(m, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto L
J:
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T != 0 {
		goto M
	}
N:
	aH = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[aH].(func(*base.Module, int32))(m, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
M:
	g = T
O:
	U = *(*int32)(unsafe.Add(a, uint32(g)+24))
	Fn12449(m, g)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if aF == 0 {
		goto P
	}
h:
	if U != 0 {
		g = U
		goto O
	}
	goto N
P:
	Fn12410(m, g)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn1549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, c, d, e, O, v, w, l, x, P, f, y, b, Q, R, g int32
	var S, T, z, n, o, A, U, B, h, V, W, X, Y, p, C, q int32
	var r, D, Z, E, i, F, G, H, aa, ab, ac, s, I, t, u, J int32
	var ad, K, j, L, ae, af, ag, k int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int64
	N = *(*int32)(unsafe.Add(a, _consts[13]))
	c = l1 + 16
	if c == 0 {
		goto k
	}
	d = 1
	e = Fn12257(m, c, -1, d)
	a = m.M
	if e == 0 {
		f = d
		goto a
	}
	if c == e {
		f = d
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if O == 58 {
		goto l
	}
	x = e
m:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	f = base.B2i32(P&255 != 0)
a:
	y = f
n:
	if y != 0 {
		goto o
	}
	if l0 != 0 {
		goto p
	}
	b = N
q:
	Q = Fn12398(m, c, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = Q
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g == 0 {
		goto h
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if S != 0 {
		goto h
	}
	return 14
k:
	y = -1
	goto n
l:
	v = 1
	w = e + v
	l = Fn12257(m, w, -1, v)
	a = m.M
	if l == 0 {
		f = d
		goto a
	}
	if w == l {
		f = d
		goto a
	}
	x = l
	goto m
o:
	return 5
p:
	b = l0
	goto q
g:
	return 0
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if T == 36 {
		goto r
	}
s:
	z = 8708488
	if g == z {
		goto t
	}
	if g == 0 {
		goto u
	}
	n = g
	o = z
v:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if A != U {
		goto w
	}
	B = 1
	if A != 0 {
		n = n + B
		o = o + B
		goto v
	}
	h = 1
c:
	if h != 0 {
		return 14
	}
x:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if V != 5 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1+20))))
	if W^1852599672|(X^115) != 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = Y
y:
	H = 14
	if G != 29 {
		k = H
		goto d
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+16))
	an = *(*int64)(unsafe.Add(a, uint32(b+24)))
	ao = *(*int64)(unsafe.Add(a, uint32(b+32)))
	ap = *(*int64)(unsafe.Add(a, uint32(b+37)))
	if am^8588134942460114024|(an^8245860241316411255)|(ao^8660193591981911911|(ap^3419197954076454704)) == 0 {
		goto j
	}
	k = H
d:
	return k
r:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ai = *(*int64)(unsafe.Add(a, uint32(b+24)))
	aj = *(*int64)(unsafe.Add(a, uint32(b+32)))
	ak = *(*int64)(unsafe.Add(a, uint32(b+40)))
	al = int64(*(*uint32)(unsafe.Add(a, uint32(b+48))))
	if ah^8588134942460114024|(ai^8245860241316411255)|(aj^4121127138782359399|(ak^8315172552237332537))|(al^1701011824) == 0 {
		goto x
	}
	goto s
t:
	h = 1
	goto c
u:
	h = 0
	goto c
w:
	h = 0
	goto c
b:
	L = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ae != 0 {
		k = L
		goto d
	}
	af = Fn12622(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = af
	k = L
	goto d
j:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ar = *(*int64)(unsafe.Add(a, uint32(b+24)))
	as = *(*int64)(unsafe.Add(a, uint32(b+32)))
	at = *(*int64)(unsafe.Add(a, uint32(b+37)))
	if aq^8588134942460114024|(ar^8245860241316411255)|(as^8660193591981911911|(at^3419197954076454704)) != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aa == 5 {
		goto z
	}
A:
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	I = 8527451
	if s == I {
		goto B
	}
	if s == 0 {
		goto C
	}
	t = s
	u = I
D:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if J != ad {
		goto E
	}
	K = 1
	if J != 0 {
		t = t + K
		u = u + K
		goto D
	}
	j = 1
e:
	if j != 0 {
		goto b
	}
	return 14
F:
	if F != 29 {
		goto b
	}
	goto j
i:
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	C = 8527451
	if p == C {
		goto G
	}
	if p == 0 {
		goto H
	}
	q = p
	r = C
I:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if D != Z {
		goto J
	}
	E = 1
	if D != 0 {
		q = q + E
		r = r + E
		goto I
	}
	i = 1
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		goto F
	}
	G = F
	goto y
G:
	i = 1
	goto f
H:
	i = 0
	goto f
J:
	i = 0
	goto f
z:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1+20))))
	if ab^1852599672|(ac^115) == 0 {
		goto b
	}
	goto A
B:
	j = 1
	goto e
C:
	j = 0
	goto e
E:
	j = 0
	goto e
}
func Fn1659(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, e, g, t, h, u, o, v, i, D, E, F, G, H, w int32
	var I, J, K, c, p, L, N, x, O, P, Q, q, R, S, j, k int32
	var T, d, U, V, y, W, l, X, r, Y, n, Z, b, aa, z, s int32
	var A, f, ab int32
	B = m.G0
	m.G0 = B - 32
	C = m.G0
	if C < 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1122
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t
	f = h
a:
	ab = m.G0
	m.G0 = ab + 32
	return f
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	o = u
g:
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i = *(*int32)(unsafe.Add(a, uint32(o)+44))
	if v != 1 {
		goto h
	}
	if i != 0 {
		o = i
		goto g
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1122
	D = *(*int32)(unsafe.Add(a, uint32(e)+16))
	E = *(*int32)(unsafe.Add(a, uint32(u)+48))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, D, F, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if J&4 != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if K != 0 {
		goto c
	}
	if w != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = *(*int32)(unsafe.Add(a, uint32(p)+12))
	N = *(*int32)(unsafe.Add(a, uint32(L)+48))
	x = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if x == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1122
	q = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if q != 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	j = S
	k = 0
l:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn2963(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	if k != 0 {
		goto m
	}
n:
	V = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if V == 1 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = d
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W
	l = d
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	f = l
	goto a
r:
	n = i
s:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn2963(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	s = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if s != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if z == 1 {
		goto v
	}
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1122
	f = b
	goto a
h:
	if i != 0 {
		goto r
	}
	goto i
b:
	return 0
c:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if r == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	f = Y
	goto a
j:
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if O != 0 {
		P = *(*int32)(unsafe.Add(a, uint32(c)+4))
		*(*int32)(unsafe.Add(a, uint32(l0))) = P
		Q = *(*int32)(unsafe.Add(a, uint32(c)))
		f = Q
		goto a
	}
	f = 0
	goto a
k:
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = R
	l = q
	goto q
m:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = d
	goto n
o:
	y = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if y != 0 {
		j = y
		k = d
		goto l
	}
	goto p
w:
	f = 0
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = b
	goto u
v:
	A = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if A != 0 {
		n = A
		goto s
	}
	goto d
	goto d
}
func Fn2224(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, p, j, c, q, d, r, s, t, e, u, f, v, w, k int32
	var x, g, y, l, C, h, n, o, z, A, D, E, F, i, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X int32
	B = m.G0
	b = B - 16
	m.G0 = b
	p = 56
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = int32(uint32(j)>>3) & 63
	if uint32(c) < uint32(p) {
		q = p
	} else {
		q = 120
	}
	d = q - c
	r = d << 3
	s = r + j
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = t + int32(uint32(d)>>29) + base.B2i32(uint32(s) < uint32(r))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	e = 64 - c
	if uint32(e) <= uint32(d) {
		u = l1 + 24
		if e != 0 {
			base.MemoryCopy(m, u+c, int32(20765968), e)
		} else {
		}
		Fn2223(m, l1, u)
		a = m.M
		if uint32(c^127) < uint32(d) {
			f = e
			for {
				Fn2223(m, l1, f+20765968)
				a = m.M
				v = f - -64
				if uint32(f+127) < uint32(d) {
					f = v
					continue
				}
				break
				break
			}
			w = v
		} else {
			w = e
		}
		k = w
		x = 0
	} else {
		k = 0
		x = c
	}
	g = l1 + 24
	y = d - k
	if y != 0 {
		base.MemoryCopy(m, x+g, k+20765968, y)
	} else {
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l - -64
	C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = C + base.B2i32(4294967231 < uint32(l))
	h = int32(uint32(l)>>3) & 63
	if 56 <= uint32(h) {
		n = 64 - h
		if n != 0 {
			base.MemoryCopy(m, h+g, b+8, n)
		} else {
		}
		Fn2223(m, l1, g)
		a = m.M
		o = n
		z = 0
	} else {
		o = 0
		z = h
	}
	A = 8 - o
	if A != 0 {
		base.MemoryCopy(m, z+g, b+8+o, A)
	} else {
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(D)
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = 8
	G = int32(uint32(F) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(I)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = int32(uint32(K) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(L)
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(N)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(O)
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = int32(uint32(Q) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(T)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = int32(uint32(V) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(X)
	base.MemoryFill(m, l1, int32(0), int32(88))
	m.G0 = b + 16
	return
}
func Fn2687(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, D, b, E, l, F, d, G, H, n, o, I, e, f, p, J int32
	var K, q, r, L, g, h, s, N, O, t, u, P, i, j, v, w int32
	var x, y, Q, k, R, S, T, U, V, W, X, z, Y, Z, aa, ab int32
	var A, ac, ad, B, ae, af, ag, ah, C, ai, aj, ak, al, am, an, ao int32
	_ = R
	c = 0
	D = m.G0
	b = D - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 3 {
		goto f
	}
	d = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 6 {
		goto g
	}
	n = 1
	o = Fn9542(m, d, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if o == 0 {
		i = d
		j = n
		goto c
	}
	e = o
h:
	f = l0 - -64
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if J == 6 {
		goto i
	}
	q = 2
	r = Fn9542(m, f, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if r == 0 {
		i = f
		j = q
		goto c
	}
	g = r
j:
	h = l0 + 80
	s = *(*int32)(unsafe.Add(a, uint32(g)+12))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if N == 6 {
		goto k
	}
	t = 3
	u = Fn9542(m, h, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if u != 0 {
		k = u
		goto d
	}
	i = h
	j = t
c:
	v = i
	w = 4
	x = j
	y = 9
l:
	Fn9525(m, y, x, 0, w, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
d:
	if 157 <= uint32(p) {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+12))
	z = b + 8
	base.MemoryFill(m, z, int32(0), int32(80))
	Fn2680(m, z)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if s != 0 {
		goto n
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
o:
	if p != 0 {
		goto p
	}
	ac = Fn2382(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	B = ac
q:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+92))
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ag = Fn24970(m, ae, af, B, 0, b+8|4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	C = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if C == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai == 0 {
		goto e
	}
	Fn9438(m, C)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
e:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[14])) = ak
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < al {
		goto r
	}
	Fn2686(m, b+8, k+16, X, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
s:
	Fn2681(m, b+8)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
f:
	l = 3
	Fn9524(m, l, l)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		v = c
		w = c
		x = c
		y = 1
		goto l
	}
a:
	return
g:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	e = H
	goto h
i:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	g = K
	goto j
k:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	k = O
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = 156
	R = Fn11843(m, b+8, 0, 8517996, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn2376(m, 1, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9438(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
n:
	Fn2363(m, b+92, b+88, g+16, s, b+8|4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aa <= 0 {
		goto o
	}
	Fn2376(m, 1, 9172919)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	B = e + 16
	goto q
r:
	Fn2379(m, b+8, 8923575)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto s
}
func Fn2843(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, N, s, O, t, P, k, Q, R, u, v, S, w, x, y, z int32
	var T, d, f, e, U, l, V, A, W, B, C, X, n, o, c, p int32
	var Y, q, Z, aa, g, ab, r, ac, b, ad, D, ae, af, E, F, G int32
	var H, ag, h, I, ah, J, ai, aj, i, ak, K, al, L int32
	j = 0
	Fn2371(m, j)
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
	v = Fn9542(m, k, u)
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
	Fn9525(m, x, y, 0, z, w)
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
	Fn2371(m, e)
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
	Fn26910(m, n, n, n, o, B, -1, c)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p <= 0 {
		goto e
	}
	if p == 15 {
		goto e
	}
	Fn2377(m, e, p, 9172989)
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
	Fn9524(m, t, t)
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
	Fn11869(m, A, 8604678, A)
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
	Fn2377(m, e, C, 9172989)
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
	g = Fn25031(m, Z, o, aa, q, q, c)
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
	Fn2377(m, e, r, 8642796)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
f:
	b = Fn9485(m, g&-8+24)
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
	H = Fn25031(m, ae, o, af, E, G, c)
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
	Fn9438(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	i = aj
c:
	Fn2377(m, e, i, 8642796)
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
	Fn27978(m, b)
	a = m.M
	i = h
	goto c
m:
	L = 6
	goto n
}
func Fn4045(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, s, b, t, u, v, i, w, x, j, k, d, y, z, A, B int32
	var l, C, D, E, n, F, G, g, h, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, c, W, X, o, Y, Z, aa, ab, ac int32
	var ad, p, ae, af, q, r, ag, e, ah, ai, aj int32
	var ak int64
	_ = T
	f = 0
	s = m.G0
	b = s - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	v = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 100
	if u == 8 {
		goto f
	}
	i = f
g:
	w = Fn9561(m, t, i, 8744571, b - -64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if j == 0 {
		goto h
	}
	d = j
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if y&83 != 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if B != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if l == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if C == 0 {
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	if D == 8 {
		goto k
	}
	n = 3
l:
	Fn9533(m, n, 8584044, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = b + 112
	return
f:
	i = l0 + 16
	goto g
a:
	return
h:
	k = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	d = k
	goto i
j:
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	Fn11869(m, 0, 8908106, b+48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g = *(*int32)(unsafe.Add(a, uint32(G)))
	h = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if h == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(K) <= 1 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn4132(m, b+80, P, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if R == 7 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ak
	goto b
k:
	n = 2
	goto l
m:
	H = *(*int32)(unsafe.Add(a, uint32(g)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	Fn11869(m, 0, 8914978, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
n:
	L = *(*int32)(unsafe.Add(a, uint32(g)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
o:
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	T = Fn9569(m, l1, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = Fn11342(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn11796(m, b+80)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Y = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if Y != 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)+204))
	if Z != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = c
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)+104))
	q = *(*int32)(unsafe.Add(a, uint32(af)+188))
	if q == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(r)+16))
	e = 0
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn10032(m, q, r, ag, e, e, e, ah, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
e:
	Fn9562(m, l1, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ac&64 != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	p = ad - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto c
	}
	Fn11314(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4269(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, d, J, K, L int32
	var e, b, N, O, P, Q, R, S, T, U, V, W, f, X, g, Y int32
	var Z int32
	var aa float64
	_, _, _, _, _, _, _, _, _, _, _, _ = i, l, o, q, s, u, w, y, D, J, R, T
	c = 0
	h = 1
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(h)
	i = 25634220
	j = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = c
	k = *(*int32)(unsafe.Add(a, _consts[19]))
	l = 25634172
	n = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, _consts[20])) = 0
	o = 25634208
	p = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = 3195
	q = 25634204
	r = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = 3196
	s = 25634200
	t = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = 3197
	u = 25634192
	v = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = c
	w = 25634184
	x = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = 3198
	y = 25634180
	z = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = 3199
	A = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[28])) = A
	B = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[30])) = B
	C = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[32])) = C
	D = 25636284
	E = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = 0
	F = Fn8930(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	*(*uint8)(unsafe.Add(a, _consts[34])) = uint8(H)
	I = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(I)+240)) = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = E
	if F == 0 {
		goto b
	}
	Fn4228(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = -1
c:
	*(*int32)(unsafe.Add(a, _consts[18])) = j
	*(*int32)(unsafe.Add(a, _consts[19])) = k
	*(*int32)(unsafe.Add(a, _consts[20])) = n
	*(*int32)(unsafe.Add(a, _consts[21])) = p
	*(*int32)(unsafe.Add(a, _consts[22])) = r
	*(*int32)(unsafe.Add(a, _consts[23])) = t
	*(*int32)(unsafe.Add(a, _consts[24])) = v
	*(*int32)(unsafe.Add(a, _consts[25])) = x
	*(*int32)(unsafe.Add(a, _consts[26])) = z
	Y = 0
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(Y)
	Fn9092(m)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		return g
	}
a:
	return 0
b:
	d = 1
	*(*uint8)(unsafe.Add(a, _consts[36])) = uint8(d)
	*(*uint8)(unsafe.Add(a, _consts[37])) = uint8(d)
	J = 25633888
	K = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = K&-16 | 0
	*(*int32)(unsafe.Add(a, _consts[39])) = 0
	aa = Fn9104(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[40])) = 0
	e = 1
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(e)
	*(*uint8)(unsafe.Add(a, _consts[42])) = uint8(e)
	*(*int64)(unsafe.Add(a, _consts[43])) = base.I64_trunc_sat_f64_s(aa)
	b = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = b
	*(*int32)(unsafe.Add(a, _consts[45])) = b
	*(*int32)(unsafe.Add(a, _consts[46])) = b
	N = *(*int32)(unsafe.Add(a, _consts[47]))
	O = Fn4276(m, N, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[48]))
	R = Fn27888(m, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 25633452
	U = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	V = 0
	*(*uint8)(unsafe.Add(a, _consts[49])) = uint8(V)
	Fn8931(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[50])) = 0
	*(*uint8)(unsafe.Add(a, _consts[49])) = uint8(U)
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
func Fn4363(m *base.Module, l0 int32, l1 int32) {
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
	D = Fn9548(m, h, b+12, o)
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
	H = Fn9548(m, i, b+8, p)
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
	L = Fn9548(m, j, b+4, q)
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
	Fn9525(m, t, s, u, u, r)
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
	T = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	U = int32(*(*uint16)(unsafe.Add(a, _consts[52])))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(d-52)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = Fn4364(m, V, W, 1, 0)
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
	an = Fn4366(m, g, l1, v, al, am, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto b
	}
	ap = Fn27948(m, f, 9209722)
	a = m.M
	if ap != 0 {
		goto p
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	Fn9524(m, 0, 3)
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
	Fn11869(m, 0, 8893807, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
o:
	w = Fn11253(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = Fn4365(m, g, aa, ab, w)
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
	Fn11795(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
f:
	ai = Fn27948(m, f, 9209722)
	a = m.M
	if ai != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn4327(m, aj, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto r
p:
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn4327(m, aq, g)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4373(m *base.Module, l0 int32, l1 int32) {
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
	I = Fn9548(m, f, b+12, n)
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
	Fn9525(m, r, t, 0, u, s)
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
	X = Fn4360(m, b+16, e-88, 1)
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
	Fn9524(m, 2, 3)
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
	D = Fn9555(m, d, b+52, b+48, l)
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
	Fn11869(m, 0, 8893807, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
l:
	v = 0
	Fn11869(m, v, 8759153, v)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
n:
	Fn9533(m, 1, 9205604, 0)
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
	Fn9538(m, 1)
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
	Fn11796(m, b+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4517(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, y, b, z, n, A, f, B, g, C, D, o, E, F, e, p int32
	var G, H, h, q, r, I, s, t, J, K, L, N, O, i, c, P int32
	var Q, R, S, T, U, V, u, W, v, w, j, X, k, Y, Z, aa int32
	var ab int32
	var d, x, ac int64
	l = 0
	d = 0
	y = m.G0
	b = y - 80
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
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if z != 2 {
		goto d
	}
	g = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 6 {
		goto e
	}
	o = Fn9542(m, g, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if o != 0 {
		e = o
		goto c
	}
	Fn9525(m, 9, 1, 0, 4, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
d:
	n = 2
	Fn9524(m, n, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	Fn9525(m, 1, f, f, f, f)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto b
	}
a:
	return
c:
	p = l0 - -64
	G = Fn9627(m, p, b+32, b+8, b+4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s-8)))
	J = *(*int32)(unsafe.Add(a, uint32(t)+60))
	if J == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = Fn9493(m, 1, 28)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = Fn20112(m, Q, e+16, c, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto h
	}
	Fn9622(m, b+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	e = D
	goto c
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h != 0 {
		goto i
	}
	q = 9
j:
	if h != 0 {
		goto k
	}
	r = 12
l:
	Fn9525(m, q, 2, h, r, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
i:
	q = 2
	goto j
k:
	r = 0
	goto l
g:
	K = *(*int32)(unsafe.Add(a, uint32(s)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 16
	Fn11869(m, 0, 8893807, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn9622(m, b+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
h:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if T&64 == 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	x = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
	ac = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	if base.I32_wrap_i64(x) == 25637016 {
		goto o
	}
p:
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if j != 0 {
		goto q
	}
r:
	k = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if k != 0 {
		goto s
	}
t:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
m:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
	goto n
o:
	u = Fn9469(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = c + 8
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	base.MemoryCopy(m, u, w, int32(156))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	goto p
q:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
	goto r
s:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Y + 1
	goto t
}
func Fn4978(m *base.Module, l0 int32, l1 int32) {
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
	aH = Fn9548(m, t, b+8, S)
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
	Fn9525(m, x, w, 0, u, v)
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
	*(*uint8)(unsafe.Add(a, _consts[53])) = uint8(aZ)
	goto o
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[54])) = U
	z = U
	A = 4
	B = 25545772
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
	X = 25545748
	*(*int32)(unsafe.Add(a, _consts[55])) = 624
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[54]))
	aN = *(*int32)(unsafe.Add(a, _consts[56]))
	if aN != 0 {
		goto r
	}
	c = Y
	aa = Z
s:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = aO ^ int32(uint32(k&2147483646|aa&-2147483648)>>(uint(ab)%32)) ^ (0-k&ab)&-1727483681
	if c == 904 {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))) = aS ^ int32(uint32(K&2147483646|k&-2147483648)>>(uint(an)%32)) ^ (0-K&an)&-1727483681
	c = c + 8
	aa = K
	goto s
b:
	Fn4943(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto f
u:
	*(*int32)(unsafe.Add(a, _consts[56])) = 1
	Fn11863(m, 8192, 8912497, 0)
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
	*(*int32)(unsafe.Add(a, _consts[56])) = 0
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
	Fn9524(m, 0, 2)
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
	*(*int32)(unsafe.Add(a, _consts[56])) = 0
	goto b
v:
	aE = Fn9548(m, s, b+12, 1)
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
	*(*int32)(unsafe.Add(a, _consts[55])) = 0
	goto f
r:
	d = Y
	L = Z
x:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	ao = 0
	ap = 1
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54]))) = aT ^ (ao-L&ap)&-1727483681 ^ int32(uint32(o&2147483646|L&-2147483648)>>(uint(ap)%32))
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
	aY = *(*int32)(unsafe.Add(a, _consts[54]))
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
	al = *(*int32)(unsafe.Add(a, _consts[54]))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(e+916))) = aR ^ int32(uint32(al&2147483646|n&-2147483648)>>(uint(am)%32)) ^ (0-al&am)&-1727483681
	goto i
y:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	aq = 1
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58]))) = aU ^ (0-o&aq)&-1727483681 ^ int32(uint32(ar&2147483646|o&-2147483648)>>(uint(aq)%32))
	d = d + 8
	L = ar
	goto x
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
	P = Fn5332(m, l0, b, c, c+4, 0)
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
func Fn5171(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
	P = Fn5374(m, l0, b, c, c+4, 0)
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
func Fn5172(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
func Fn5182(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
	P = Fn5353(m, l0, b, c, c+4, 0)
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
func Fn5185(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
	P = Fn5394(m, l0, b, c, c+4, 0)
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
func Fn5198(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
func Fn5230(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
	P = Fn5360(m, l0, b, c, c+4, 0)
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
func Fn5260(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
func Fn5266(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
func Fn5267(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
func Fn5268(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
func Fn5269(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
	P = Fn5384(m, l0, b, c, c+4, 0)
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
func Fn5278(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
	P = Fn5391(m, l0, b, c, c+4, 0)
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
func Fn5279(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
	P = Fn5420(m, l0, b, c, c+4, 0)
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
func Fn5285(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
	P = Fn5423(m, l0, b, c, c+4, 0)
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
	ab = Fn5530(m, l0, l1, b, 0, aa)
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
func Fn5287(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
	ab = Fn5454(m, l0, l1, b, 0, aa)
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
	P = Fn5426(m, l0, b, c, c+4, 0)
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
	P = Fn5408(m, l0, b, c, c+4, 0)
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
func Fn5293(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
	P = Fn5400(m, l0, b, c, c+4, 0)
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
func Fn5296(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
	P = Fn5342(m, l0, b, c, c+4, 0)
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
	ab = Fn5534(m, l0, l1, b, 0, aa)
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
	P = Fn5401(m, l0, b, c, c+4, 0)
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
	ab = Fn5555(m, l0, l1, b, 0, aa)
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
	ab = Fn5523(m, l0, l1, b, 0, aa)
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
	P = Fn5407(m, l0, b, c, c+4, 0)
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
	ab = Fn5523(m, l0, l1, b, 0, aa)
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
	P = Fn5414(m, l0, b, c, c+4, 0)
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
func Fn5923(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	e = Fn9493(m, l2, 4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if l2 != 0 {
		goto d
	}
e:
	Fn9438(m, e)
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
	ah = Fn27955(m, j)
	a = m.M
	G = Fn27943(m, j, 58, ah+1)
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
	g = Fn5544(m, j, G-j, V, az, aA, ak, W, W)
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
	Fn5436(m, g, an, ao)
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
	as = Fn9111(m, b+X, 1024, 8431132, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = g
	av = Fn11292(m, au, b+16, as, b+1040)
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
	ac = 25709960
	ay = *(*int64)(unsafe.Add(a, _consts[62]))
	Z = ay*6364136223846793005 + 1
	*(*int64)(unsafe.Add(a, _consts[62])) = Z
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
func Fn6149(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, B, C, D, E, c, l, F, G, n, H, I, o int32
	var J, p, q, K, L, d, N, O, P, r, Q, e, s, R, S, f int32
	var T, g, U, V, W, i, X, j, t, Y, Z, aa, k, u, ab, h int32
	var ac, ad, v, ae, af, ag, w, x int32
	_, _ = V, af
	y = m.G0
	b = y - 32
	m.G0 = b
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 27
	B = Fn9560(m, A, 9287642, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if D == 1 {
		goto f
	}
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(E-16)))
	if c == 0 {
		goto h
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if I&1 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if o == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[63]))
	p = *(*int32)(unsafe.Add(a, uint32(J+o)))
	if p != 0 {
		goto i
	}
j:
	K = Fn9563(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = K
d:
	N = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if N == 0 {
		goto k
	}
	O = Fn11253(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if r == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = Q
	s = r * 24
l:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if R == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if S&T == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(e+20)))
	U = *(*int32)(unsafe.Add(a, _consts[64]))
	V = Fn9569(m, b+8, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(i-8))) = 7
	*(*int32)(unsafe.Add(a, uint32(i-16))) = f
	X = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(i-12))) = X
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = g
	t = 6
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if Y&64 == 0 {
		goto m
	}
	k = j
	u = t
n:
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = u
	ab = *(*int32)(unsafe.Add(a, uint32(f)+24))
	h = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = h
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ac&64 != 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ad + 1
	v = 262
p:
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = v
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = Fn11301(m, ae, b+8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
e:
	w = 24
	x = s - w
	if x != 0 {
		e = e + w
		s = x
		goto l
	}
b:
	m.G0 = b + 32
	return
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 7
	goto g
h:
	l = *(*int32)(unsafe.Add(a, _consts[65]))
	if l != 0 {
		goto q
	}
r:
	n = 0
	Fn11869(m, n, 8491073, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
q:
	F = *(*int32)(unsafe.Add(a, uint32(l)+16))
	G = *(*int32)(unsafe.Add(a, _consts[66]))
	if F == G {
		goto b
	}
	goto r
c:
	d = c + 132
	goto d
i:
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if q != 0 {
		d = q
		goto d
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	goto b
m:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = aa
	u = 262
	goto n
o:
	v = t
	goto p
}
func Fn6401(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, ao, ap, S, p, d, aq, x, ar, y, z, A, T, as, U int32
	var i, q, at, B, C, D, V, au, W, j, X, av, Y, r, e, aw int32
	var E, ax, F, G, H, Z, ay, aa, k, s, az, I, J, K, ab, aA int32
	var ac, l, ad, ae, t, f, aB, u, aC, L, N, O, af, aD, ag, n int32
	var ah, ai, v, g, aE, w, aF, P, Q, R, aj, aG, ak, o, al, b int32
	var am, aH, an int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	switch ao - 1 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
o:
	if l1 == 0 {
		goto b
	}
	if h != 0 {
		goto p
	}
	ae = 8
q:
	if c != 0 {
		goto r
	}
	t = 0
s:
	f = l1
t:
	aB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aB != 1 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if c == 0 {
		goto u
	}
	if u == 0 {
		goto k
	}
v:
	L = *(*int32)(unsafe.Add(a, uint32(u+ae)))
	if L == t {
		goto w
	}
	if L == 0 {
		goto x
	}
	if t == 0 {
		goto y
	}
	N = L
	O = t
z:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if af != aD {
		goto A
	}
	ag = 1
	if af != 0 {
		N = N + ag
		O = O + ag
		goto z
	}
	n = 1
c:
	if n != 0 {
		b = f
		goto a
	}
k:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ah != 0 {
		f = ah
		goto t
	}
b:
	an = 0
B:
	return an
a:
	if l2 == 0 {
		an = b
		goto B
	}
	am = 0
	Fn6406(m, l0, b, l0+32, am, am, c, h)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto C
	}
	return b
D:
	if l1 == 0 {
		goto b
	}
	if h != 0 {
		goto E
	}
	ai = 8
F:
	if c != 0 {
		goto G
	}
	v = 0
H:
	g = l1
I:
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aE != 2 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if c == 0 {
		goto J
	}
	if w == 0 {
		goto l
	}
K:
	P = *(*int32)(unsafe.Add(a, uint32(w+ai)))
	if P == v {
		goto L
	}
	if P == 0 {
		goto M
	}
	if v == 0 {
		goto N
	}
	Q = P
	R = v
O:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aj != aG {
		goto P
	}
	ak = 1
	if aj != 0 {
		Q = Q + ak
		R = R + ak
		goto O
	}
	o = 1
d:
	if o != 0 {
		b = g
		goto a
	}
l:
	al = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if al != 0 {
		g = al
		goto I
	}
	goto b
m:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if av == 0 {
		goto o
	}
	if l1 == 0 {
		goto b
	}
	if h != 0 {
		goto Q
	}
	Y = 8
R:
	if c != 0 {
		goto S
	}
	r = 0
T:
	e = l1
U:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aw != 1 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = ax + 16
	if E == F {
		goto V
	}
	if E == 0 {
		goto W
	}
	if F == 0 {
		goto X
	}
	G = E
	H = F
Y:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if Z != ay {
		goto Z
	}
	aa = 1
	if Z != 0 {
		G = G + aa
		H = H + aa
		goto Y
	}
	k = 1
e:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if c == 0 {
		goto aa
	}
	if s == 0 {
		goto i
	}
ab:
	I = *(*int32)(unsafe.Add(a, uint32(s+Y)))
	if I == r {
		goto ac
	}
	if I == 0 {
		goto ad
	}
	if r == 0 {
		goto ae
	}
	J = I
	K = r
af:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ab != aA {
		goto ag
	}
	ac = 1
	if ab != 0 {
		J = J + ac
		K = K + ac
		goto af
	}
	l = 1
f:
	if l != 0 {
		b = e
		goto a
	}
i:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if ad != 0 {
		e = ad
		goto U
	}
	goto b
n:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ap == 0 {
		goto D
	}
	if l1 == 0 {
		goto b
	}
	if h != 0 {
		goto ah
	}
	S = 8
ai:
	if c != 0 {
		goto aj
	}
	p = 0
ak:
	d = l1
al:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aq != 2 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = ar + 16
	if x == y {
		goto am
	}
	if x == 0 {
		goto an
	}
	if y == 0 {
		goto ao
	}
	z = x
	A = y
ap:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if T != as {
		goto aq
	}
	U = 1
	if T != 0 {
		z = z + U
		A = A + U
		goto ap
	}
	i = 1
g:
	if i == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if c == 0 {
		goto ar
	}
	if q == 0 {
		goto j
	}
as:
	B = *(*int32)(unsafe.Add(a, uint32(q+S)))
	if B == p {
		goto at
	}
	if B == 0 {
		goto au
	}
	if p == 0 {
		goto av
	}
	C = B
	D = p
aw:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if V != au {
		goto ax
	}
	W = 1
	if V != 0 {
		C = C + W
		D = D + W
		goto aw
	}
	j = 1
h:
	if j != 0 {
		b = d
		goto a
	}
j:
	X = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if X != 0 {
		d = X
		goto al
	}
	goto b
ah:
	S = 12
	goto ai
aj:
	p = c + 16
	goto ak
am:
	i = 1
	goto g
an:
	i = 0
	goto g
ao:
	i = 0
	goto g
aq:
	i = 0
	goto g
ar:
	if q == 0 {
		b = d
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if at != 0 {
		goto as
	}
	b = d
	goto a
at:
	j = 1
	goto h
au:
	j = 0
	goto h
av:
	j = 0
	goto h
ax:
	j = 0
	goto h
Q:
	Y = 12
	goto R
S:
	r = c + 16
	goto T
V:
	k = 1
	goto e
W:
	k = 0
	goto e
X:
	k = 0
	goto e
Z:
	k = 0
	goto e
aa:
	if s == 0 {
		b = e
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if az == 0 {
		b = e
		goto a
	}
	goto ab
ac:
	l = 1
	goto f
ad:
	l = 0
	goto f
ae:
	l = 0
	goto f
ag:
	l = 0
	goto f
p:
	ae = 12
	goto q
r:
	t = c + 16
	goto s
u:
	if u == 0 {
		b = f
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aC == 0 {
		b = f
		goto a
	}
	goto v
w:
	n = 1
	goto c
x:
	n = 0
	goto c
y:
	n = 0
	goto c
A:
	n = 0
	goto c
E:
	ai = 12
	goto F
G:
	v = c + 16
	goto H
J:
	if w == 0 {
		b = g
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aF == 0 {
		b = g
		goto a
	}
	goto K
L:
	o = 1
	goto d
M:
	o = 0
	goto d
N:
	o = 0
	goto d
P:
	o = 0
	goto d
C:
	return 0
}
func Fn6562(m *base.Module, l0 int32, l1 int32) {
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
	b5 = Fn9560(m, b4, 8514385, g)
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
	K = Fn9463(m)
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
	b7 = *(*int32)(unsafe.Add(a, _consts[65]))
	Fn6476(m, b7)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
d:
	ca = *(*int32)(unsafe.Add(a, _consts[67]))
	Fn9536(m, ca, 1, 8748625, 0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto b
e:
	cd = *(*int32)(unsafe.Add(a, _consts[67]))
	Fn9536(m, cd, 2, 8748625, 0)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7075(m *base.Module, l0 int32, l1 int32) {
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
	af = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 20
	ag = Fn9560(m, ae, 9067766, d)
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
	aw = Fn7066(m, d+24, e, b)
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
	aD = Fn27942(m, n+16, c+16, T)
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
	Fn9438(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	h = x
d:
	aH = *(*int32)(unsafe.Add(a, _consts[65]))
	if aH != 0 {
		goto B
	}
	if h != 0 {
		goto k
	}
	aM = Fn7069(m, g, b)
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
	Fn11207(m, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
l:
	aS = *(*int32)(unsafe.Add(a, _consts[65]))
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
	ay = Fn11765(m, c)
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
	Fn11207(m, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
I:
	Fn11591(m, b)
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
	Fn11207(m, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto c
C:
	Fn11591(m, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto l
J:
	Fn11591(m, b)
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
func Fn7945(m *base.Module, l0 int32, l1 int32) {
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
	T = *(*int32)(unsafe.Add(a, _consts[69]))
	U = *(*int32)(unsafe.Add(a, uint32(T)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
a:
	m.G0 = e + 16
	return
c:
	h = 1
	Fn9524(m, h, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	f = 0
	Fn9525(m, 1, f, f, f, f)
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
	l = Fn11325(m, 25640828, L)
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
	R = *(*int32)(unsafe.Add(a, _consts[69]))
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
	C = *(*int32)(unsafe.Add(a, _consts[69]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+184))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	goto a
h:
	A = *(*int32)(unsafe.Add(a, _consts[69]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+120))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	goto a
g:
	y = *(*int32)(unsafe.Add(a, _consts[69]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+220))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	goto a
f:
	w = *(*int32)(unsafe.Add(a, _consts[69]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+216))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	goto a
e:
	u = *(*int32)(unsafe.Add(a, _consts[69]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+212))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	goto a
d:
	s = *(*int32)(unsafe.Add(a, _consts[69]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+248))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	goto a
o:
	j = b + 16
	c = Fn27955(m, j)
	a = m.M
	d = Fn9485(m, c&-8+24)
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
	P = Fn11845(m, 0, 9232973, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	goto a
}
func Fn8135(m *base.Module, l0 int32, l1 int32) {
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
	aa = Fn27955(m, d)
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
	Fn9649(m, af, I, 8448181, 4, ag)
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
	Fn9525(m, L, q, 0, q, K)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
f:
	t = 1
	Fn9524(m, t, t)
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
	S = Fn9548(m, h, c+12, 1)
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
	Fn9646(m, Q, w, 8448181, 4)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 8448181
	ac = *(*int32)(unsafe.Add(a, _consts[70]))
	ad = Fn10001(m, ac, 0, 8921822, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	H = -1
	goto n
}
func Fn8172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	l = Fn8268(m, k, l0, l0+l1, 23095016)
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
	L = Fn8258(m, b+92, 23095016)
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
	U = Fn27939(m, r, s, 10)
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
	W = *(*int32)(unsafe.Add(a, _consts[70]))
	X = Fn9980(m, W, 8844814, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	Fn8267(m, b+92, 23095016)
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
	ab = *(*int32)(unsafe.Add(a, _consts[71]))
	ac = Fn9980(m, ab, 9087827, 0)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		goto b
	}
a:
	return 0
e:
	w = *(*int32)(unsafe.Add(a, _consts[72]))
	if w != 0 {
		goto p
	}
	if l4 != 0 {
		goto b
	}
	if l != 1 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, _consts[70]))
	z = Fn9980(m, y, 8921987, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
p:
	Fn9513(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	n = b + 8
	base.MemoryFill(m, n, int32(0), int32(84))
	o = Fn8278(m, n, b+92, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o != 0 {
		goto q
	}
	Fn8267(m, b+92, 23095016)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.MemoryCopy(m, b+92, b+8, int32(84))
	goto g
q:
	C = *(*int32)(unsafe.Add(a, _consts[72]))
	if C != 0 {
		goto r
	}
	if l4 != 0 {
		goto b
	}
	if o == 5 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, _consts[71]))
	I = Fn9980(m, H, 9087726, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
r:
	Fn9513(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
s:
	E = *(*int32)(unsafe.Add(a, _consts[70]))
	F = Fn9980(m, E, 8784703, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
h:
	O = *(*int32)(unsafe.Add(a, _consts[72]))
	if O != 0 {
		goto t
	}
	if l4 != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[71]))
	R = Fn9980(m, Q, 9087827, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
t:
	Fn9513(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
c:
	j = Fn9493(m, 1, 176)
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
func Fn8315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = Fn9469(m)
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
	Fn10032(m, h, ad, ae, b, 5, b+16, w, w)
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
	Fn9438(m, ai)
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
	Fn9438(m, am)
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
	Fn9438(m, aq)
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
	Fn9438(m, au)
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
	Fn11632(m, b)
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
	H = Fn27955(m, l1)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = Fn8306(m, l1, H, I)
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
	L = Fn27955(m, l2)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = Fn8306(m, l2, L, N)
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
	Q = Fn27955(m, l3)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = Fn8306(m, l3, Q, R)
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
	U = Fn27955(m, l4)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = Fn8306(m, l4, U, V)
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
func Fn8543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, j, w, x, y, z, A, B, C, D, g, h, E, F, k int32
	var G, l, H, I, J, K, L, N, O, P, n, Q, d, R, o, p int32
	var S, q, f, T, e, U, r, i, V, W, X, Y, s, t, u, Z int32
	var aa, ab, ac, c, ad, ae, af int32
	var ag, ah int64
	v = m.G0
	b = v - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if l2 != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 108
	B = Fn9560(m, A, 8701652, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(D-32)))
	if g != 0 {
		goto g
	}
h:
	Fn11873(m, 8490889, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = b + 112
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l3 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 36
	y = Fn9560(m, j, 9066092, b+32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != -1 {
		goto d
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 36
	w = Fn9560(m, j, 8701671, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != -1 {
		goto d
	}
	goto b
a:
	return
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	if F == 1 {
		goto k
	}
	if l2 != 0 {
		goto l
	}
	ag = int64(*(*int32)(unsafe.Add(a, uint32(b)+108)))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = Fn27664(m, h, ag, N, b+40)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h != 0 {
		goto j
	}
	goto h
k:
	k = 0
	Fn11869(m, k, 8915667, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
e:
	n = b + 40
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = R - 32
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == d {
		c = d
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if S != 114 {
		c = d
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		c = d
		goto c
	}
	ah = *(*int64)(unsafe.Add(a, uint32(n)+16))
	f = Fn27577(m, q, ah, Q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if f == 0 {
		c = d
		goto c
	}
	e = Fn9459(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	r = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	V = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = V + 1
	if f == r {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+24))
	s = int32(uint32(Y)>>6) & 1
n:
	if 0 < s {
		goto o
	}
	t = 23109444
p:
	u = Fn9228(m, t, e, 0, 8990680)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ab = Fn9494(m, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+96)) = ab
	c = u
c:
	if c != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	l = *(*int32)(unsafe.Add(a, uint32(b)+36))
	H = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if H == 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	K = Fn27663(m, h, l+16, J, b+40)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	Fn9538(m, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
m:
	s = -1
	goto n
o:
	t = 23109408
	goto p
q:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	af = ae | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(af)
	goto b
}
func Fn9894(m *base.Module, l0 int32, l1 int32) {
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
	Fn9894(m, l0, aX)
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
	I = *(*int32)(unsafe.Add(a, _consts[74]))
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
	al = Fn27942(m, h+16, b+16, N)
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
	ar = *(*int32)(unsafe.Add(a, _consts[69]))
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
	at = Fn11297(m, l0, b)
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
	ag = Fn11765(m, b)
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
	Fn9894(m, l0, ax)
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
	Fn11252(m, c, aH, C, C)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(aJ)
	Fn9894(m, c, aG)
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
	Fn11312(m, c)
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
	aD = Fn11297(m, l0, aC)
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
	aP = Fn11308(m, c, aO)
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
	Fn11320(m, l0, c, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	goto h
	goto h
}
func Fn9920(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn9876(m)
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
	aA = *(*int32)(unsafe.Add(a, _consts[75]))
	if uint32(d) <= uint32(aA) {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn9904(m, l0, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn9905(m, aB, l0, l1)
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
	Z = Fn11646(m, C)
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
	af = Fn11646(m, D)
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
	Fn9438(m, b)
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
	Fn9438(m, c)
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
	ar = *(*int32)(unsafe.Add(a, _consts[69]))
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
	at = Fn9906(m, d+8, l1, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == -1 {
		goto u
	}
	ax = Fn9900(m, l0, 31, d+8, 0)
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
	av = Fn9908(m, l0, l1, R, R)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10337(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn11641(m, f)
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
	Fn11795(m, R)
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
	Fn11795(m, ar)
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
	Fn11795(m, am)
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
	Fn9438(m, b)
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
	Fn10314(m, d, l0+V, l1, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if X == 0 {
		goto c
	}
	c = 25636024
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
func Fn10666(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn11641(m, g)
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
	Fn11795(m, ah)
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
	Fn9438(m, c)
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
	Fn9481(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10813(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10097(m, q, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = 25636024
i:
	h = 0
	N = Fn9626(m, s, h, h, h, b+12, b+8)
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
	Fn11871(m, 8579132, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9438(m, aa)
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
	ah = *(*int32)(unsafe.Add(a, _consts[77]))
	o = *(*int32)(unsafe.Add(a, _consts[78]))
	if uint32(ah-o) < uint32(n) {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = o + n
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
	Fn10109(m, c)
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
	P = *(*int32)(unsafe.Add(a, _consts[65]))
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
	T = *(*int32)(unsafe.Add(a, _consts[63]))
	U = *(*int32)(unsafe.Add(a, uint32(T+k)))
	z = U
	goto s
l:
	F = E
	goto m
k:
	ai = Fn10053(m, n)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = ai
	I = f | 262144
	goto c
}
func Fn10838(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, g, B, e, l, C, D, E, F, G, H, I, J, K, L, N int32
	var O, n, o, P, p, q, Q, R, S, r, b, s, T, c, U, j int32
	var V, t, W, u, X, Y, Z, h, aa, i, ab, ac, v, ad, ae, k int32
	var af, ag, ah, d, w, ai, x, y, aj, ak, al, am, an, z, ao, ap int32
	var aq, ar, as, at, au, av, aw, f int32
	var ax int64
	_, _, _ = ah, aj, ap
	A = m.G0
	g = A - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + B
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l != 6 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = Fn10839(m, C, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	c = E
d:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if V == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	u = W - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11795(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
e:
	Z = *(*int32)(unsafe.Add(a, _consts[65]))
	if Z != 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = av
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aw + 28
c:
	m.G0 = g + 16
	return f
j:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if n == 10 {
		goto k
	}
	p = e
	q = n
l:
	switch q&255 - 2 {
	case 0, 1, 16:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	case 7:
		goto s
	case 8, 9, 13, 15:
		goto t
	case 10:
		goto u
	case 11:
		goto v
	case 12:
		goto w
	case 14:
		goto x
	case 17:
		goto y
	default:
		r = 8710061
	}
z:
	b = r
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	s = 0
	Fn11869(m, s, 8838090, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	c = s
	goto d
A:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = Fn10837(m, K, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	c = N
	goto d
B:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = Fn10840(m, G, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	c = I
	goto d
h:
	switch l - 7 {
	case 0:
		goto A
	case 1:
		goto B
	default:
		goto j
	}
b:
	return 0
m:
	r = 8704188
	goto z
t:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	b = 8493834
	goto a
x:
	b = 8894789
	goto a
w:
	b = 8890053
	goto a
q:
	b = 8414624
	goto a
v:
	b = 8837936
	goto a
u:
	b = 8838188
	goto a
s:
	b = 8868385
	goto a
p:
	b = 8757634
	goto a
o:
	b = 8493975
	goto a
n:
	b = 8459706
	goto a
r:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b = S + 16
	goto a
k:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	p = o + 8
	q = P
	goto l
i:
	if c != 0 {
		goto C
	}
D:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = au
	goto c
C:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if aa&4 != 0 {
		goto E
	}
F:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if ag&4 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = c
	goto D
E:
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ab&64 != 0 {
		k = h
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	v = ac - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		k = h
		goto f
	}
	Fn9438(m, i)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = ae
f:
	Fn11569(m, k)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto F
G:
	ah = 25636336
	d = *(*int32)(unsafe.Add(a, _consts[79]))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, _consts[79])) = w
	ax = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, _consts[78])) = ax
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = ai - d
	if x == 16384 {
		goto H
	}
	z = *(*int32)(unsafe.Add(a, _consts[80]))
	if 31 < uint32(z) {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, _consts[81]))
	if x != ao {
		goto g
	}
	ap = 25637460
	aq = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aq
	*(*int32)(unsafe.Add(a, _consts[80])) = z + 1
	*(*int32)(unsafe.Add(a, _consts[82])) = d
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = ar
	goto c
H:
	y = *(*int32)(unsafe.Add(a, _consts[83]))
	if uint32(y) <= 31 {
		goto I
	}
	Fn9438(m, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = an
	goto c
I:
	aj = 25637468
	ak = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	*(*int32)(unsafe.Add(a, _consts[83])) = y + 1
	*(*int32)(unsafe.Add(a, _consts[84])) = d
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = al
	goto c
g:
	Fn9438(m, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = at
	goto c
}
func Fn10940(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, v, w, x, y, z, l, c, f, A, B, n, C, D, d, E int32
	var F, o, G, H, e, p, g, h, I, q, J, K, L, r, N, i int32
	var j, O, k, P, Q, s, t, R, S, T, u int32
	var U, V int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if v&2 != 0 {
		goto d
	}
	Fn11796(m, b+56)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn11796(m, b+72)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+5)))
	if B&16 != 0 {
		goto e
	}
	if f == 0 {
		goto f
	}
	e = c
	p = f
g:
	if p&255 == 10 {
		goto h
	}
	V = *(*int64)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if L == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N + 1
b:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	if k&65280 != 0 {
		goto i
	}
	s = k
j:
	if s&255 != 4 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t <= R {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
c:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if S != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return 1
d:
	w = Fn10924(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return w
	}
a:
	return 0
e:
	switch f {
	case 0:
		goto m
	default:
	case 10:
		goto n
	}
o:
	d = Fn9460(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	U = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = U
	o = d
p:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto o
n:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = C + 1
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	o = D
	goto p
f:
	Fn10097(m, l, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	e = 25636024
	p = H
	goto g
h:
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	if q&65280 == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = J + 1
	goto b
i:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = P + 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	s = Q
	goto j
k:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + T
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 1
	goto l
}
func Fn10972(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, U, d, b, V, W, u, X, Y, g, h, i, v, n, w, o int32
	var x, y, Z, e, p, z, aa, ab, A, ac, ad, B, C, D, E, F int32
	var G, ae, H, af, I, j, q, J, f, k, K, L, r, N, ag, s int32
	var l, O, ah, ai, P, Q, R, S, t, aj, T int32
	var ak int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = l0 + aj
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(T))) = 23159960
c:
	return l1 + 28
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(U)+20))
	b = Fn11256(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + W
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(u))) = b
	Fn11262(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = Y + g<<4
	if uint32(c) <= uint32(d) {
		goto d
	}
	if d != 0 {
		goto e
	}
	E = h
	F = g
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(G)+60))
	H = 4
	af = *(*int32)(unsafe.Add(a, uint32(G)+44))
	I = E
	j = d
	q = F
	J = l0 + ae<<(uint(H)%32) + af<<(uint(H)%32) + 48
g:
	if uint32(j) < uint32(c) {
		goto h
	}
	t = q
i:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	goto c
a:
	return 0
d:
	I = h
	j = 0
	q = g
	J = l0 + 48
	goto g
e:
	i = 0
	v = d
j:
	n = h + i
	w = l0 + i
	o = *(*int32)(unsafe.Add(a, uint32(w+56)))
	if o != 0 {
		goto k
	}
	B = 1
l:
	*(*int32)(unsafe.Add(a, uint32(n+8))) = B
	C = i + 16
	D = v - 1
	if D != 0 {
		i = C
		v = D
		goto j
	}
	E = h + C
	F = d + g
	goto f
k:
	x = w + 48
	if o&255 != 10 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	Z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	e = y + 8
	p = Z
n:
	if p&65280 != 0 {
		goto o
	}
	A = p
p:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	*(*int32)(unsafe.Add(a, uint32(n+4))) = ac
	B = A
	goto l
m:
	e = x
	p = o
	goto n
o:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aa + 1
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = ab
	goto p
h:
	f = J
	k = I
	K = c - j
q:
	L = 8
	r = *(*int32)(unsafe.Add(a, uint32(f+L)))
	if r != 0 {
		goto r
	}
	Q = 1
s:
	*(*int32)(unsafe.Add(a, uint32(k+L))) = Q
	R = 16
	S = K - 1
	if S != 0 {
		f = f + R
		k = k + R
		K = S
		goto q
	}
	t = c + q - j
	goto i
r:
	if r&255 == 10 {
		goto t
	}
	s = r
	l = f
u:
	if s&65280 != 0 {
		goto v
	}
	P = s
w:
	ak = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(k))) = ak
	Q = P
	goto s
t:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)+16))
	s = ag
	l = N + 8
	goto u
v:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l)+8))
	P = ai
	goto w
}
func Fn11012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn10540(m, e)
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
	aN = Fn27942(m, q+16, c+16, aa)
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
	Fn11863(m, 8192, 8940184, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
L:
	aH = *(*int32)(unsafe.Add(a, _consts[13]))
	c = aH
	goto c
M:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	Fn11863(m, 2, 9241943, d)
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
	Fn11643(m, b)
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
	Fn11314(m, l0)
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
	Fn11644(m, b)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		j = 0
		goto o
	}
a:
	return 0
T:
	Fn11644(m, b)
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
	aA = *(*int32)(unsafe.Add(a, _consts[65]))
	if aA == V {
		i = j
		goto i
	}
	s = V
	goto f
K:
	Fn10091(m, l2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto L
E:
	aI = Fn11765(m, c)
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
func Fn12340(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var s, t, d, u, v, e, w, x, y, j, a, k, l, n, o, p int32
	var h, z, A, f, B, C, q, i, r, b, g, D int32
	if l0 == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	t = m.G0
	d = t - 32
	m.G0 = d
	if l1 == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(c, uint32(l0)+512))
	v = *(*int32)(unsafe.Add(c, uint32(l0)+516))
	e = Fn12178(m, l1, 1, u, v, d+28)
	c = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if e != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(c, uint32(d)+28))
	f = Fn12338(m, s, A)
	c = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	switch f - 1524 {
	case 0:
		goto k
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto e
	case 19:
		i = 2
		goto f
	default:
	}
	if f == 0 {
		goto d
	}
	if f != 1500 {
		goto e
	}
k:
	C = *(*int32)(unsafe.Add(c, uint32(l0)+104))
	if C != 0 {
		goto l
	}
	q = 1
m:
	i = q
f:
	switch f - 1 {
	case 0:
		goto n
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		r = 8782231
		goto r
	case 6:
		goto s
	case 7:
		goto t
	case 8:
		goto u
	case 17:
		goto v
	case 18:
		goto w
	case 19:
		goto x
	case 20:
		goto y
	case 22:
		goto z
	case 23:
		goto A
	case 24:
		goto B
	case 31:
		goto C
	case 32:
		goto D
	case 33:
		goto E
	case 35, 36:
		goto F
	case 37:
		goto G
	case 38:
		goto H
	case 42:
		goto I
	case 43:
		goto J
	case 45:
		goto K
	case 47:
		goto L
	case 48:
		goto M
	case 49:
		goto N
	case 50:
		goto O
	case 51:
		goto P
	case 53:
		goto Q
	case 54:
		goto R
	case 55:
		goto S
	case 56:
		goto T
	case 58:
		goto U
	case 59:
		goto V
	case 60:
		goto W
	case 61:
		goto X
	case 63:
		goto Y
	case 66:
		goto Z
	case 68:
		goto aa
	case 69:
		goto ab
	case 70:
		goto ac
	case 72:
		goto ad
	case 73:
		goto ae
	case 74:
		goto af
	case 77:
		goto ag
	case 78:
		goto ah
	case 79:
		goto ai
	case 80:
		goto aj
	case 81:
		goto ak
	case 82:
		goto al
	case 83:
		goto am
	case 84:
		goto an
	case 85:
		goto ao
	case 87:
		goto ap
	case 88:
		goto aq
	case 91:
		goto ar
	case 94:
		goto as
	case 95:
		goto at
	case 109:
		goto au
	case 113:
		goto av
	case 114:
		goto g
	case 115:
		goto aw
	case 116:
		goto ax
	case 117:
		goto ay
	default:
	}
	switch f - 1500 {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		goto aB
	case 3:
		goto aC
	case 4:
		goto aD
	case 5:
		goto aE
	case 6:
		goto aF
	case 7:
		goto aG
	case 8:
		goto aH
	case 9:
		goto aI
	case 10:
		goto aJ
	case 11:
		goto aK
	case 12:
		goto aL
	case 13:
		goto aM
	case 14:
		goto aN
	case 15:
		goto g
	case 16:
		goto aO
	case 17:
		goto aP
	case 18:
		goto aQ
	case 19:
		goto aR
	case 20:
		goto aS
	case 21:
		goto aT
	case 22:
		goto aU
	case 23:
		goto aV
	case 24:
		goto aW
	case 25:
		goto aX
	case 26:
		goto aY
	case 27:
		goto aZ
	case 28:
		goto a0
	case 29:
		goto a1
	case 30:
		goto a2
	case 31:
		goto a3
	case 32:
		goto a4
	case 33:
		goto a5
	case 34:
		goto a6
	case 35:
		goto a7
	case 36:
		goto a8
	case 37:
		goto a9
	case 38:
		goto ba
	case 39:
		goto bb
	case 40:
		goto bc
	case 41:
		goto bd
	case 42:
		goto be
	case 43:
		goto bf
	case 44:
		goto bg
	case 45:
		goto bh
	case 46:
		goto bi
	case 47:
		goto bj
	case 48:
		goto bk
	case 49:
		goto bl
	case 50:
		goto bm
	case 51:
		goto bn
	case 52:
		goto bo
	case 53:
		goto bp
	case 54:
		goto bq
	case 55:
		goto br
	case 56:
		goto bs
	case 57:
		goto bt
	default:
	}
o:
	r = 8847984
r:
	b = r
a:
	g = 0
	*(*int32)(unsafe.Add(c, uint32(d)+20)) = g
	*(*int32)(unsafe.Add(c, uint32(d)+16)) = b
	Fn12326(m, l0, 8, f, i, g, g, g, g, 9313814, d+16)
	c = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
d:
	m.G0 = d + 32
	return
i:
	return
c:
	return
j:
	x = base.B2i32(e != 32)
	if x == 0 {
		goto bu
	}
	switch e - 1 {
	case 0:
		goto bv
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto bw
	case 3:
		goto bx
	case 4:
		goto by
	case 5:
		j = 8782231
		goto bz
	case 6:
		goto bA
	case 7:
		goto bB
	case 8:
		goto bC
	case 17:
		goto bD
	case 18:
		goto bE
	case 19:
		goto bF
	case 20:
		goto bG
	case 22:
		goto bH
	case 23:
		goto bI
	case 24:
		goto bJ
	case 31:
		goto bK
	case 32:
		goto bL
	case 33:
		goto bM
	case 35, 36:
		goto bN
	case 37:
		goto bO
	case 38:
		goto bP
	case 42:
		goto bQ
	case 43:
		goto bR
	case 45:
		goto bS
	case 47:
		goto bT
	case 48:
		goto bU
	case 49:
		goto bV
	case 50:
		goto bW
	case 51:
		goto bX
	case 53:
		goto bY
	case 54:
		goto bZ
	case 55:
		goto b0
	case 56:
		goto b1
	case 58:
		goto b2
	case 59:
		goto b3
	case 60:
		goto b4
	case 61:
		goto b5
	case 63:
		goto b6
	case 66:
		goto b7
	case 68:
		goto b8
	case 69:
		goto b9
	case 70:
		goto ca
	case 72:
		goto cb
	case 73:
		goto cc
	case 74:
		goto cd
	case 77:
		goto ce
	case 78:
		goto cf
	case 79:
		goto cg
	case 80:
		goto ch
	case 81:
		goto ci
	case 82:
		goto cj
	case 83:
		goto ck
	case 84:
		goto cl
	case 85:
		goto cm
	case 87:
		goto cn
	case 88:
		goto co
	case 91:
		goto cp
	case 94:
		goto cq
	case 95:
		goto cr
	case 109:
		goto cs
	case 113:
		goto ct
	case 114:
		goto h
	case 115:
		goto cu
	case 116:
		goto cv
	case 117:
		goto cw
	default:
	}
	switch e - 1500 {
	case 0:
		goto cx
	case 1:
		goto cy
	case 2:
		goto cz
	case 3:
		goto cA
	case 4:
		goto cB
	case 5:
		goto cC
	case 6:
		goto cD
	case 7:
		goto cE
	case 8:
		goto cF
	case 9:
		goto cG
	case 10:
		goto cH
	case 11:
		goto cI
	case 12:
		goto cJ
	case 13:
		goto cK
	case 14:
		goto cL
	case 15:
		goto h
	case 16:
		goto cM
	case 17:
		goto cN
	case 18:
		goto cO
	case 19:
		goto cP
	case 20:
		goto cQ
	case 21:
		goto cR
	case 22:
		goto cS
	case 23:
		goto cT
	case 24:
		goto cU
	case 25:
		goto cV
	case 26:
		goto cW
	case 27:
		goto cX
	case 28:
		goto cY
	case 29:
		goto cZ
	case 30:
		goto c0
	case 31:
		goto c1
	case 32:
		goto c2
	case 33:
		goto c3
	case 34:
		goto c4
	case 35:
		goto c5
	case 36:
		goto c6
	case 37:
		goto c7
	case 38:
		goto c8
	case 39:
		goto c9
	case 40:
		goto da
	case 41:
		goto db
	case 42:
		goto dc
	case 43:
		goto dd
	case 44:
		goto de
	case 45:
		goto df
	case 46:
		goto dg
	case 47:
		goto dh
	case 48:
		goto di
	case 49:
		goto dj
	case 50:
		goto dk
	case 51:
		goto dl
	case 52:
		goto dm
	case 53:
		goto dn
	case 54:
		goto do
	case 55:
		goto dp
	case 56:
		goto dq
	case 57:
		goto dr
	default:
	}
bw:
	j = 8847984
bz:
	a = j
b:
	k = *(*int32)(unsafe.Add(c, uint32(l0)+32))
	*(*int32)(unsafe.Add(c, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(c, uint32(d))) = a
	if k != 0 {
		goto ds
	}
	l = 1
dt:
	n = 3
	if k != 0 {
		goto du
	}
	o = n
dv:
	if e != 32 {
		goto dw
	}
	p = o
dx:
	h = 0
	Fn12326(m, l0, l, e, p, l1, h, h, h, 9312218, d)
	c = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	goto d
bu:
	Fn12242(m, l0, 32, 9312518, l1, 0)
	c = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	goto d
dr:
	a = 8704451
	goto b
dq:
	a = 8403380
	goto b
dp:
	a = 8796871
	goto b
do:
	a = 8796945
	goto b
dn:
	a = 8719826
	goto b
dm:
	a = 8913087
	goto b
dl:
	a = 8907313
	goto b
dk:
	a = 8484498
	goto b
dj:
	a = 8590991
	goto b
di:
	a = 8710124
	goto b
dh:
	a = 8436728
	goto b
dg:
	a = 8591069
	goto b
df:
	a = 8590796
	goto b
de:
	a = 8589328
	goto b
dd:
	a = 8392755
	goto b
dc:
	a = 8721439
	goto b
db:
	a = 8437914
	goto b
da:
	a = 8511675
	goto b
c9:
	a = 8722333
	goto b
c8:
	a = 8698073
	goto b
c7:
	a = 8843456
	goto b
c6:
	a = 8816206
	goto b
c5:
	a = 8897885
	goto b
c4:
	a = 8510638
	goto b
c3:
	a = 8659806
	goto b
c2:
	a = 8902004
	goto b
c1:
	a = 8391051
	goto b
c0:
	a = 8396211
	goto b
cZ:
	a = 8903988
	goto b
cY:
	a = 8872648
	goto b
cX:
	a = 8874390
	goto b
cW:
	a = 8838796
	goto b
cV:
	a = 8588863
	goto b
cU:
	a = 8395825
	goto b
cT:
	a = 8872672
	goto b
cS:
	a = 8698000
	goto b
cR:
	a = 8750773
	goto b
cQ:
	a = 8736022
	goto b
cP:
	a = 8533634
	goto b
cO:
	a = 8547728
	goto b
cN:
	a = 8396337
	goto b
cM:
	a = 8588482
	goto b
cL:
	a = 8711800
	goto b
cK:
	a = 8510551
	goto b
cJ:
	a = 8843851
	goto b
cI:
	a = 8510759
	goto b
cH:
	a = 8501018
	goto b
cG:
	a = 8590169
	goto b
cF:
	a = 8934476
	goto b
cE:
	a = 8543642
	goto b
cD:
	a = 8927668
	goto b
cC:
	a = 8394596
	goto b
cB:
	a = 8848283
	goto b
cA:
	a = 8582861
	goto b
cz:
	a = 8838233
	goto b
cy:
	a = 8929579
	goto b
cx:
	a = 8592251
	goto b
bC:
	a = 8601802
	goto b
bK:
	a = 8762507
	goto b
cv:
	a = 8392786
	goto b
cu:
	a = 8551947
	goto b
h:
	a = 8464191
	goto b
ct:
	a = 8934763
	goto b
ch:
	a = 8762168
	goto b
cs:
	a = 8750872
	goto b
cr:
	a = 8669475
	goto b
cm:
	a = 8720911
	goto b
cl:
	a = 8935852
	goto b
by:
	a = 8464673
	goto b
bx:
	a = 8391071
	goto b
ce:
	a = 9265304
	goto b
cf:
	a = 8826196
	goto b
bL:
	a = 9286225
	goto b
bM:
	a = 9271275
	goto b
cd:
	a = 9268582
	goto b
cc:
	a = 8880471
	goto b
b4:
	a = 8907543
	goto b
bH:
	a = 9268599
	goto b
ci:
	a = 8817123
	goto b
b1:
	a = 8907029
	goto b
b0:
	a = 8917191
	goto b
b2:
	a = 8915280
	goto b
cq:
	a = 8906663
	goto b
b3:
	a = 8481132
	goto b
cw:
	a = 8481272
	goto b
cj:
	a = 8906954
	goto b
cb:
	a = 9268569
	goto b
bG:
	a = 8481211
	goto b
bZ:
	a = 8907108
	goto b
bY:
	a = 8907146
	goto b
b8:
	a = 8906991
	goto b
bX:
	a = 8907068
	goto b
bW:
	a = 8660290
	goto b
b7:
	a = 8660250
	goto b
bV:
	a = 8660208
	goto b
cp:
	a = 8895295
	goto b
ck:
	a = 8917005
	goto b
bU:
	a = 8660751
	goto b
bT:
	a = 8806536
	goto b
b6:
	a = 8826742
	goto b
bS:
	a = 8825374
	goto b
cg:
	a = 9235406
	goto b
ca:
	a = 8753033
	goto b
b9:
	a = 8753184
	goto b
b5:
	a = 8460261
	goto b
bR:
	a = 8907211
	goto b
bQ:
	a = 8907181
	goto b
bO:
	a = 8538880
	goto b
bP:
	a = 8907287
	goto b
cn:
	a = 8481169
	goto b
bN:
	a = 8907258
	goto b
co:
	a = 8626288
	goto b
bJ:
	a = 9268624
	goto b
bI:
	a = 8825789
	goto b
bF:
	a = 8745530
	goto b
bE:
	a = 8745492
	goto b
bD:
	a = 8464618
	goto b
bv:
	a = 8590594
	goto b
bB:
	a = 8783238
	goto b
bA:
	a = 8782266
	goto b
ds:
	l = 5
	goto dt
du:
	o = 2
	goto dv
dw:
	p = n
	goto dx
e:
	i = 3
	goto f
l:
	q = 2
	goto m
bt:
	b = 8704451
	goto a
bs:
	b = 8403380
	goto a
br:
	b = 8796871
	goto a
bq:
	b = 8796945
	goto a
bp:
	b = 8719826
	goto a
bo:
	b = 8913087
	goto a
bn:
	b = 8907313
	goto a
bm:
	b = 8484498
	goto a
bl:
	b = 8590991
	goto a
bk:
	b = 8710124
	goto a
bj:
	b = 8436728
	goto a
bi:
	b = 8591069
	goto a
bh:
	b = 8590796
	goto a
bg:
	b = 8589328
	goto a
bf:
	b = 8392755
	goto a
be:
	b = 8721439
	goto a
bd:
	b = 8437914
	goto a
bc:
	b = 8511675
	goto a
bb:
	b = 8722333
	goto a
ba:
	b = 8698073
	goto a
a9:
	b = 8843456
	goto a
a8:
	b = 8816206
	goto a
a7:
	b = 8897885
	goto a
a6:
	b = 8510638
	goto a
a5:
	b = 8659806
	goto a
a4:
	b = 8902004
	goto a
a3:
	b = 8391051
	goto a
a2:
	b = 8396211
	goto a
a1:
	b = 8903988
	goto a
a0:
	b = 8872648
	goto a
aZ:
	b = 8874390
	goto a
aY:
	b = 8838796
	goto a
aX:
	b = 8588863
	goto a
aW:
	b = 8395825
	goto a
aV:
	b = 8872672
	goto a
aU:
	b = 8698000
	goto a
aT:
	b = 8750773
	goto a
aS:
	b = 8736022
	goto a
aR:
	b = 8533634
	goto a
aQ:
	b = 8547728
	goto a
aP:
	b = 8396337
	goto a
aO:
	b = 8588482
	goto a
aN:
	b = 8711800
	goto a
aM:
	b = 8510551
	goto a
aL:
	b = 8843851
	goto a
aK:
	b = 8510759
	goto a
aJ:
	b = 8501018
	goto a
aI:
	b = 8590169
	goto a
aH:
	b = 8934476
	goto a
aG:
	b = 8543642
	goto a
aF:
	b = 8927668
	goto a
aE:
	b = 8394596
	goto a
aD:
	b = 8848283
	goto a
aC:
	b = 8582861
	goto a
aB:
	b = 8838233
	goto a
aA:
	b = 8929579
	goto a
az:
	b = 8592251
	goto a
u:
	b = 8601802
	goto a
C:
	b = 8762507
	goto a
ax:
	b = 8392786
	goto a
aw:
	b = 8551947
	goto a
g:
	b = 8464191
	goto a
av:
	b = 8934763
	goto a
aj:
	b = 8762168
	goto a
au:
	b = 8750872
	goto a
at:
	b = 8669475
	goto a
ao:
	b = 8720911
	goto a
an:
	b = 8935852
	goto a
q:
	b = 8464673
	goto a
p:
	b = 8391071
	goto a
ag:
	b = 9265304
	goto a
ah:
	b = 8826196
	goto a
D:
	b = 9286225
	goto a
E:
	b = 9271275
	goto a
af:
	b = 9268582
	goto a
ae:
	b = 8880471
	goto a
W:
	b = 8907543
	goto a
z:
	b = 9268599
	goto a
ak:
	b = 8817123
	goto a
T:
	b = 8907029
	goto a
S:
	b = 8917191
	goto a
U:
	b = 8915280
	goto a
as:
	b = 8906663
	goto a
V:
	b = 8481132
	goto a
ay:
	b = 8481272
	goto a
al:
	b = 8906954
	goto a
ad:
	b = 9268569
	goto a
y:
	b = 8481211
	goto a
R:
	b = 8907108
	goto a
Q:
	b = 8907146
	goto a
aa:
	b = 8906991
	goto a
P:
	b = 8907068
	goto a
O:
	b = 8660290
	goto a
Z:
	b = 8660250
	goto a
N:
	b = 8660208
	goto a
ar:
	b = 8895295
	goto a
am:
	b = 8917005
	goto a
M:
	b = 8660751
	goto a
L:
	b = 8806536
	goto a
Y:
	b = 8826742
	goto a
K:
	b = 8825374
	goto a
ai:
	b = 9235406
	goto a
ac:
	b = 8753033
	goto a
ab:
	b = 8753184
	goto a
X:
	b = 8460261
	goto a
J:
	b = 8907211
	goto a
I:
	b = 8907181
	goto a
G:
	b = 8538880
	goto a
H:
	b = 8907287
	goto a
ap:
	b = 8481169
	goto a
F:
	b = 8907258
	goto a
aq:
	b = 8626288
	goto a
B:
	b = 9268624
	goto a
A:
	b = 8825789
	goto a
x:
	b = 8745530
	goto a
w:
	b = 8745492
	goto a
v:
	b = 8464618
	goto a
n:
	b = 8590594
	goto a
t:
	b = 8783238
	goto a
s:
	b = 8782266
	goto a
}
func Fn12694(m *base.Module, l0 int32, l1 int32) int32 {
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
	ab = Fn27955(m, C)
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
	G = 8479955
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
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[86]))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[86]))))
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
func Fn12711(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, g, t, u, v, w, x, y, z, A, B, C, D, E, F int32
	var G, d, H, I, b, h, i, J, K, L, N, O, P, Q, j, R int32
	var S, T, U, V, W, X, c, e, k, Y, Z, aa, ab, ac, l, n int32
	var ad, ae, af, ag, ah, o, ai, aj, ak, f, al, am, an, p, q, ao int32
	var ap, aq, ar, as int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = r, t, v, y, A, D, F, H, J, L, P, T, W, aa, ae, ai
	_, _, _ = al, ap, ar
	r = Fn12586(m, l0, 10, 9293708)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if g != 0 {
		goto h
	}
i:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = Fn12618(m, l0, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn12586(m, l0, 1, 9298503)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	switch C - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2, 3:
		goto l
	default:
	}
b:
	ar = Fn12586(m, l0, 2, 9336385)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		return
	}
a:
	return
h:
	t = Fn12618(m, l0, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn12586(m, l0, 1, 9158226)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto i
l:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if d == 0 {
		goto b
	}
	H = Fn12586(m, l0, 1, 9258762)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	b = d
m:
	if b == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	switch h - 1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2, 3:
		goto p
	default:
	}
d:
	c = b
q:
	if c == d {
		f = c
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if e == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1 < uint32(k-3) {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if Y == k {
		goto r
	}
s:
	aa = Fn12586(m, l0, 1, 9258561)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = 2
	n = ac - l
	if uint32(n) <= uint32(l) {
		goto t
	}
u:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c != ag {
		c = e
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	switch ah - 3 {
	case 0:
		o = 9298036
		goto g
	case 1:
		goto v
	default:
	}
w:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = ak
e:
	if f != d {
		b = f
		goto m
	}
	al = Fn12586(m, l0, 1, 9258561)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = 2
	q = an - p
	if uint32(p) < uint32(q) {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[87])))
	ap = Fn12586(m, l0, 1, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
k:
	F = Fn12586(m, l0, 3, 9008545)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
j:
	D = Fn12586(m, l0, 5, 9007079)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
n:
	W = Fn12586(m, l0, 7, 9132543)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto d
p:
	if b == d {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if j == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if R == h {
		goto x
	}
y:
	T = Fn12586(m, l0, 1, 9258762)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = V
	goto e
o:
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i != 0 {
		goto z
	}
A:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = Fn12618(m, l0, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
z:
	J = Fn12618(m, l0, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn12586(m, l0, 1, 9158226)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto A
x:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if S == 1 {
		goto c
	}
	goto y
r:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Z == 1 {
		goto f
	}
	goto s
t:
	ad = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[87])))
	ae = Fn12586(m, l0, 1, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto u
g:
	ai = Fn12586(m, l0, 3, o)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto w
v:
	o = 9290083
	goto g
}
func Fn13032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	i = *(*int32)(unsafe.Add(a, _consts[88]))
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
	R = Fn12968(m, Q+48, 10, b)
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
	Fn12202(m, U, V, W, 16, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[12]))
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
	Fn12202(m, l, n, o, 16, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ab = Fn12968(m, aa+20, 10, b)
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
	t = *(*int32)(unsafe.Add(a, _consts[88]))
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
	Fn12202(m, x, y, z, 16, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	B = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[B].(func(*base.Module, int32))(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
e:
	E = *(*int32)(unsafe.Add(a, uint32(g)+16))
	F = Fn12968(m, E+44, 5, b)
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
	Fn12202(m, I, J, K, 16, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[12]))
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
	Fn12202(m, ae, af, ag, 16, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn13226(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, j, c, V, s, W, v, X, w, Y, Z, x, aa, ab, k, y int32
	var z, A, B, t, C, ac, D, E, l, F, e, n, G, ad, ae, af int32
	var d, H, I, J, ag, K, L, f, N, ah, o, p, ai, aj, ak, al int32
	var am, q, g, O, u, P, Q, R, an, b, S, h, T, ao, U, i int32
	var ap, aq, ar, as, at, au, av int32
	r = 0
	j = m.G0
	c = j + -64
	m.G0 = c
	if l0 == r {
		goto b
	}
	if l1 != 2 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s <= 1 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	if X == 4 {
		goto m
	}
	Fn13222(m, l0, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	if aa == 4 {
		goto n
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8813760
	Fn13163(m, l0, 11, 9313814, j+-48)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	return
k:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8503715
	Fn13163(m, l0, 12, 9313814, j+-16)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto b
	}
a:
	return
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8591548
	Fn13163(m, l0, 23, 9313814, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
o:
	q = *(*int32)(unsafe.Add(a, uint32(f)+24))
	g = *(*int32)(unsafe.Add(a, uint32(e)+24))
	O = 0
	if q == O {
		goto c
	}
	if g == 0 {
		goto c
	}
	u = Fn27955(m, g)
	a = m.M
	if u <= 0 {
		goto p
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if P == 0 {
		goto c
	}
	Q = 0
	if Q < u {
		goto q
	}
	R = Q
r:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	b = q
	S = P
s:
	if S&255 != an {
		goto g
	}
	if b == g {
		goto t
	}
	h = 0
u:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b+h))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g+h))))
	if T != ao {
		goto g
	}
	if h == R-1 {
		goto v
	}
	if T != 0 {
		h = h + 1
		goto u
	}
	i = b
d:
	ap = Fn13227(m, l0, base.B2i32(i != 0))
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn13167(m, l0, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, as, f)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, au, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, ai, o)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, ak, p)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8813760
	Fn13163(m, l0, 11, 9313814, j+-32)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D
	F = E + l<<2
	e = *(*int32)(unsafe.Add(a, uint32(F)))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = n
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == n {
		d = l
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if ad == 4 {
		d = l
		goto i
	}
	Fn13222(m, l0, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = af
i:
	if d <= 0 {
		o = n
		p = e
		goto e
	}
	H = 1
	I = d - H
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != H {
		goto w
	}
	K = 0
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K
	L = J + I<<2
	f = *(*int32)(unsafe.Add(a, uint32(L)))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if f == N {
		o = n
		p = e
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if ah == 4 {
		goto o
	}
	o = f
	p = e
	goto e
j:
	ac = *(*int32)(unsafe.Add(a, uint32(t+B<<2-8)))
	D = ac
	E = t
	l = C
	goto h
n:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k <= 0 {
		goto y
	}
	y = 1
	z = k - y
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k == y {
		D = r
		E = A
		l = 0
		goto h
	}
	B = k
	t = A
	C = z
	goto j
m:
	w = s - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	B = s
	t = Y
	C = w
	goto j
y:
	o = 0
	p = r
	goto e
w:
	ag = *(*int32)(unsafe.Add(a, uint32(J+d<<2-8)))
	K = ag
	goto x
c:
	i = O
	goto d
p:
	i = q
	goto d
q:
	R = u
	goto r
g:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if U != 0 {
		b = b + 1
		S = U
		goto s
	}
	goto c
t:
	i = b
	goto d
v:
	i = b
	goto d
}
func Fn13285(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	q = Fn13781(m, l0, l1)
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
	G = Fn15882(m, l1, 5, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto d
	}
	I = Fn15871(m, l1, 2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto d
	}
	K = Fn15882(m, l1, 1, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto d
	}
	N = Fn15871(m, l1, 2)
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
	ac = Fn15872(m, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto n
	}
o:
	Fn14959(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn14960(m, 8975409, 506, 8443737)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	j = 0
	Fn13931(m, l0, 80, 786691, j, j)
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
	Fn14959(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn14960(m, 8975409, 488, 8443737)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	o = 0
	Fn13931(m, l0, 80, 786691, o, o)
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
	h = Fn16102(m, e, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if h <= 0 {
		goto f
	}
	U = Fn15869(m, l1, h, c+12, 2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto f
	}
	W = Fn16102(m, e, c+12)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == h {
		goto q
	}
f:
	Fn14959(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn14960(m, 8975409, 500, 8443737)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	i = 0
	Fn13931(m, l0, 80, 786691, i, i)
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
	k = Fn16981(m, w, x)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if k < 0 {
		goto u
	}
	y = 520
	ak = Fn15867(m, l1, k, c+8)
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
	an = Fn16981(m, am, c+8)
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
	Fn14959(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn14960(m, 8975409, l, 8443737)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	z = 0
	Fn13931(m, l0, 80, 786691, z, z)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	b = x
	goto b
n:
	ae = Fn15871(m, l1, 2)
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
	as = Fn15872(m, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto v
	}
i:
	Fn14959(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn14960(m, 8975409, 525, 8443737)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	n = 0
	Fn13931(m, l0, 80, 786691, n, n)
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
	au = Fn15872(m, l1)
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
func Fn14870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a9 = Fn14808(m, l0, l1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ag = Fn14808(m, l0, l2)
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
	P = Fn14312(m, bk)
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
	Fn14317(m, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Q = Fn14319(m, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	R = Fn14319(m, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	q = Fn14319(m, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	g = Fn14319(m, b)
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
	Fn14316(m, aE)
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
func Fn15137(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn15762(m, D, 10)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	e = Fn15787(m, F)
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
	f = Fn15786(m, e, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if f != 0 {
		goto h
	}
i:
	O = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	ar = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	at = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 9355702
	r = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	Q = P & 254
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	l = Fn15768(m, R, 20, i+-36, i+-32, d)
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
	ab = Fn16042(m, aa)
	a = m.M
	if ab == 0 {
		h = j
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	w = Fn16462(m, ac, g-1)
	a = m.M
	if w != 0 {
		goto o
	}
	x = 0
p:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = Fn16042(m, ae)
	a = m.M
	h = x
c:
	Fn14959(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn14960(m, 8982381, 420, 8741210)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = Fn15764(m, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	y = 9139326
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if h != 0 {
		goto q
	}
	z = y
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	Fn14961(m, 59, v, 9232549, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = 9835
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if A != 0 {
		goto s
	}
t:
	an = Fn15762(m, l0, 10)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn16237(m, an, 9821, c)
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
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8982381, 363, 8741210)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 59, 524550, q, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
h:
	L = Fn16243(m, k, 0, f, 9355702, i+-4)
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
	Fn16244(m, k, W, n, 9355702, s, 9819, 9820)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = n
	goto k
v:
	T = Fn15786(m, e, 0)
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
	ad = Fn16462(m, w, 0)
	a = m.M
	x = ad
	goto p
q:
	z = h
	goto r
s:
	Fn16237(m, A, 9821, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto t
u:
	Fn16227(m, B)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn15193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, F, G, H, I, J, e, i, b, j, K, f, k, L, N, O int32
	var P, l, n, Q, R, S, T, c, o, p, U, V, W, X, q, r int32
	var Y, Z, aa, ab, d, s, t, ac, ad, ae, af, u, v, ag, ah, ai int32
	var aj, g, w, x, ak, al, am, an, y, z, A, ao, ap, B, h, C int32
	var D int32
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if E != 0 {
		goto g
	}
h:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if H == 0 {
		goto i
	}
j:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < e {
		goto k
	}
	D = 1
l:
	return D
a:
	return 0
g:
	F = Fn14242(m, l0, 9225772, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 1 {
		goto a
	}
	goto h
b:
	return 0
i:
	I = Fn14242(m, l0, 9212211, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I != 1 {
		goto a
	}
	goto j
k:
	i = 0
	b = e<<2 - 4
	j = e + 1
m:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(K+b)))
	k = int32(uint32(f) >> 28)
	if i|k != 0 {
		goto n
	}
	l = int32(uint32(f) >> 24)
	if l != 0 {
		n = l
		goto c
	}
	c = f
	o = 0
o:
	p = int32(uint32(c)>>20) & 15
	if o|p != 0 {
		goto p
	}
	q = int32(uint32(c)>>16) & 15
	if q != 0 {
		r = q
		goto d
	}
	d = c
	s = 0
q:
	t = int32(uint32(d)>>12) & 15
	if s|t != 0 {
		goto r
	}
	u = int32(uint32(d)>>8) & 15
	if u != 0 {
		v = u
		goto e
	}
	g = d
	w = 0
s:
	x = int32(uint32(g)>>4) & 15
	if w|x != 0 {
		goto t
	}
	y = g & 15
	if y != 0 {
		z = y
		goto f
	}
	B = 0
u:
	h = 1
	C = j - h
	if uint32(h) < uint32(C) {
		i = B
		b = b - 4
		j = C
		goto m
	}
	D = h
	goto l
f:
	A = 1
	ao = Fn14242(m, l0, z+23381040, A)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao != 1 {
		goto a
	}
	B = A
	goto u
e:
	ag = Fn14242(m, l0, v+23381040, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if ag != 1 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+b)))
	g = aj
	w = 1
	goto s
d:
	Y = Fn14242(m, l0, r+23381040, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 1 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+b)))
	d = ab
	s = 1
	goto q
c:
	Q = Fn14242(m, l0, n+23381040, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 1 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(S+b)))
	c = T
	o = 1
	goto o
n:
	L = Fn14242(m, l0, k+23381040, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 1 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+b)+3)))
	n = P & 15
	goto c
p:
	U = Fn14242(m, l0, p+23381040, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U != 1 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W+b)+2)))
	r = X & 15
	goto d
r:
	ac = Fn14242(m, l0, t+23381040, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac != 1 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+b)))
	v = int32(uint32(af)>>8) & 15
	goto e
t:
	ak = Fn14242(m, l0, x+23381040, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak != 1 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(am+b)))
	z = an & 15
	goto f
}
func Fn15862(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, E, F, G, H, p, I, q, j, c, J, r, K, L, s int32
	var N, t, u, v, w, x, d, k, y, z, O, P, e, A, Q, R int32
	var g, l, f, B, C, S, T, h, n, U, V, D, W, o, X int32
	b = l2
	i = 0
	if l1 < i {
		goto b
	}
	if l1 == 0 {
		goto f
	}
	if uint32(l1) < 1431655766 {
		goto d
	}
	if b == 0 {
		goto d
	}
	Fn14959(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn14960(m, 8977817, 354, 8629486)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 15, 113, p, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return 0
b:
	return 0
f:
	E = Fn15839(m, 1, 8977817, 350)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		return E
	}
a:
	return 0
d:
	q = 1
	if b != 0 {
		goto g
	}
	j = l1<<(uint(q)%32) | q
h:
	c = Fn15838(m, j, 8977817, 359)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	if b != 0 {
		goto i
	}
	r = 2147483647
j:
	if uint32(r) < uint32(l1) {
		goto k
	}
	t = 1
	u = l1 * 3
	if uint32(u) <= uint32(t) {
		goto l
	}
	v = u
m:
	w = 1
	if b != 0 {
		goto n
	}
	x = l1<<(uint(w)%32) | w
o:
	if c != 0 {
		goto p
	}
q:
	o = 1
e:
	if o != 0 {
		goto r
	}
	Fn15841(m, c, 8977817, 364)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
g:
	j = l1 * 3
	goto h
i:
	r = 1431655765
	goto j
k:
	Fn14959(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14960(m, 8977817, 303, 8629491)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = 0
	Fn14961(m, 15, 113, s, s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = 0
	goto e
l:
	v = t
	goto m
n:
	x = v
	goto o
s:
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn14960(m, 8977817, 315, 8629491)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	D = 0
	Fn14961(m, 15, 116, D, D)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = 0
	goto e
p:
	if uint32(j) < uint32(x) {
		goto s
	}
	if l1 == 0 {
		h = c
		goto c
	}
	if l1 != 1 {
		goto t
	}
	f = c
	B = i
u:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0+B))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(C&15)+uint32(_consts[93]))))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>4))+uint32(_consts[93]))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(T)
	if b == 0 {
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(b)
	h = f + 3
c:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(h-base.B2i32(l1 != n)&base.B2i32(b != n)))) = uint8(n)
	goto q
t:
	d = c
	k = i
w:
	y = l0 + k
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(z&15)+uint32(_consts[93]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>4))+uint32(_consts[93]))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(P)
	if b != 0 {
		goto x
	}
	e = d + 2
y:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(A&15)+uint32(_consts[93]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>4))+uint32(_consts[93]))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(R)
	if b != 0 {
		goto z
	}
	g = e + 2
A:
	l = k + 2
	if l1&-2 != l {
		d = g
		k = l
		goto w
	}
	if l1&1 == 0 {
		h = g
		goto c
	}
	f = g
	B = l
	goto u
x:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(b)
	e = d + 3
	goto y
z:
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(b)
	g = e + 3
	goto A
v:
	h = f + 2
	goto c
r:
	return c
}
func Fn15907(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, q, r, e, s, b, t, u, f, v, w, x, y, z, A, g int32
	var B, C, D, E, h, F, G, i, H, I, J, j, K, L, N, O int32
	var P, Q, k, R, S, T, l, U, V, W, n, X int32
	var o, p int64
	var c float64
	if l1 != 0 {
		goto c
	}
	d = 0
d:
	if d == 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch w - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8977195, 469, 9191571)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 15, 129, n, n)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return 0
c:
	d = l0
	goto d
e:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8977195, 396, 9191571)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 15, 786690, e, e)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return 0
	}
a:
	return 0
f:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8977195, 401, 9191571)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 15, 786690, f, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 0
i:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if O == 8 {
		goto j
	}
	Fn14959(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14960(m, 8977195, 465, 9191571)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 15, 130, l, l)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return 0
h:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch E - 4 {
	case 0:
		goto k
	default:
	case 4:
		goto l
	}
	L = Fn15908(m, l0, l1, 4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return L
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch x - 4 {
	case 0:
		goto m
	default:
	case 4:
		goto n
	}
	C = Fn15908(m, l0, l1, 4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return C
n:
	o = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint64(o+2147483648) <= 4294967295 {
		goto o
	}
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8977195, 419, 9191571)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 15, 126, g, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	return 1
o:
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(o)
	return 1
l:
	p = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint64(p) <= 2147483647 {
		goto p
	}
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8977195, 445, 9191571)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 15, 126, j, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
k:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 <= h {
		goto q
	}
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8977195, 437, 9191571)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 15, 126, i, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return 0
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	return 1
p:
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(p)
	return 1
j:
	c = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ge(c, float64(-2.147483648e+09)) == 0 {
		goto b
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto b
	}
	if base.F64_ne(c, base.F64_trunc(c)) == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_trunc_sat_f64_s(c)
		return 1
	}
b:
	Fn14959(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14960(m, 8977195, 462, 9191571)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 15, 126, k, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return 0
}
func Fn16167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	b = Fn16185(m, v, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if b == 0 {
		goto l
	}
	S = Fn16210(m, b, 26)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto m
	}
	U = Fn14963(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn16069(m, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = Fn15078(m, 0, W, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn14964(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if d != 0 {
		goto n
	}
	ad = Fn15509(m, f, l3, 0)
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
	Fn14172(m, ah)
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
	Fn14084(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	x = Fn16170(m, g, 23540636, l4, -1, l1, 0)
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
	Fn14959(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn14960(m, 8986052, j, 8420426)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	y = 0
	Fn14961(m, 35, l, y, y)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn16186(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn15057(m, k)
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
	az = Fn16457(m, ay, h)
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
	e = Fn16444(m)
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
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 10261
	goto t
d:
	if p == 0 {
		goto u
	}
v:
	Fn16186(m, h)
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
	c = Fn14131(m, 23541256)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		goto w
	}
	E = Fn16067(m, 21)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	r = Fn14086(m, 4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	if r == 0 {
		goto x
	}
	H = Fn14092(m, l1, 23540636, c+20)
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
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8986052, s, 8995862)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 35, t, u, u)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn16186(m, c)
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
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8986052, 54, 8995862)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 35, 524301, q, q)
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
	Fn14959(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14960(m, 8986052, 104, 8420426)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 35, 524301, w, w)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = 0
	goto c
q:
	Fn15057(m, d)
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
	ab = Fn14574(m, d, l3, -1, 0)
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
	Fn16448(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto v
}
func Fn16524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, D, c, E, w, i, k, F, G, H, l, I, J, x, K, y int32
	var L, j, f, N, O, P, Q, R, S, g, T, U, V, b, z, n int32
	var W, o, X, Y, Z, p, d, aa, ab, s, t, A, ac, ad, ae, af int32
	var ag, B, q, ah, ai, u, v, C, aj, ak, al, am, an, r, ao, ap int32
	var h, aq int32
	_, _ = U, ab
	e = Fn15839(m, 24, 8987268, 947)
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
	I = Fn16525(m, l0, l, e, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto q
	}
	Fn16478(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(f)+80))
	O = Fn16042(m, N)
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
	ab = Fn16042(m, aa)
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
	Fn16478(m, e)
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
	Q = Fn16862(m, f, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = Q
	goto s
t:
	T = *(*int32)(unsafe.Add(a, uint32(f)+80))
	U = Fn16042(m, T)
	a = m.M
	return 0
h:
	z = 0
	n = Fn16456(m, g, b+376, z)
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
	Fn16973(m, ao)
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
	Fn17028(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	return q
D:
	af = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Fn16973(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto k
C:
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Fn17028(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto k
B:
	am = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Fn16973(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
A:
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Fn17028(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn16837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = Fn17005(m, N)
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
	P = Fn15612(m, f, 9127648)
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
	R = Fn15616(m, f, b+16, 80, b+12)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		c = u
		goto b
	}
	v = Fn16078(m, b+16)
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
	aq = Fn17034(m, D)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	G = Fn16838(m, F, aq, b+8)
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
	Y = Fn15612(m, f, 9127648)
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
	aa = Fn15616(m, f, b+16, 80, b+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		i = x
		goto d
	}
	y = Fn16078(m, b+16)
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
	W = Fn16877(m, 0)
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
	U = Fn16877(m, j)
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
	ae = Fn17034(m, A)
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
	aj = Fn16877(m, d)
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
	B = Fn16838(m, p, ae, b+8)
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
	am = Fn17005(m, al)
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
func Fn17418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, n, z, o, A, p, B, ac, ad, ae, af, ag, C, c, D, E int32
	var F, G, H, I, J, K, d, q, r, L, e, f, N, s, t, O int32
	var u, P, v, Q, R, S int32
	var T, w, U, x, g, ah, ai, aj, V, b, W, X, y, h, i, j int64
	var k, Y, Z, aa, ab int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = 2
	z = int32(uint32(l)>>(uint(n)%32)) + l
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = int32(uint32(o)>>(uint(n)%32)) + o
	T = base.I64_extend_i32_u(A)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	B = int32(uint32(p)>>(uint(n)%32)) + p
	w = base.I64_extend_i32_u(B)
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = base.I64_extend_i32_u(o)
	x = base.I64_extend_i32_u(l)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = base.I64_extend_i32_u(C)
	c = l1
	D = l2
	E = ad
	F = ac
	G = ag
	H = ae
	I = af
	for {
		ah = int64(*(*uint32)(unsafe.Add(a, uint32(c+12))))
		ai = int64(*(*uint32)(unsafe.Add(a, uint32(c+8))))
		J = *(*int32)(unsafe.Add(a, uint32(c)))
		K = J + G
		aj = int64(*(*uint32)(unsafe.Add(a, uint32(c+4))))
		V = base.I64_extend_i32_u(base.B2i32(uint32(K) < uint32(J))) + (aj + base.I64_extend_i32_u(I))
		b = 32
		W = ai + base.I64_extend_i32_u(H) + int64(uint64(V)>>(uint(b)%64))
		X = ah + base.I64_extend_i32_u(E) + int64(uint64(W)>>(uint(b)%64))
		d = l3 + F + base.I32_wrap_i64(int64(uint64(X)>>(uint(b)%64)))
		y = 4294967295
		h = V & y
		i = base.I64_extend_i32_u(K)
		j = W & y
		k = X & y
		Y = h*w + i*g + j*T + k*base.I64_extend_i32_u(z)
		Z = base.I64_extend_i32_u(d*z) + (h*g + i*x + j*w + k*T + int64(uint64(Y)>>(uint(b)%64)))
		aa = base.I64_extend_i32_u(d*A) + (h*x + i*U + j*g + k*w) + int64(uint64(Z)>>(uint(b)%64))
		ab = base.I64_extend_i32_u(d*B) + (h*U + i*base.I64_extend_i32_u(p) + j*x + k*g) + int64(uint64(aa)>>(uint(b)%64))
		q = d*C + base.I32_wrap_i64(int64(uint64(ab)>>(uint(b)%64)))
		r = int32(uint32(q)>>2) + q&-4
		L = base.I32_wrap_i64(Y)
		e = r + L
		f = 31
		N = base.I32_wrap_i64(Z)
		s = int32(uint32(e^r|(r^L)^e)>>(uint(f)%32)) + N
		t = -1
		O = base.I32_wrap_i64(aa)
		u = int32(uint32((s^t)&N)>>(uint(f)%32)) + O
		P = base.I32_wrap_i64(ab)
		v = int32(uint32((u^t)&O)>>(uint(f)%32)) + P
		Q = int32(uint32((v^t)&P)>>(uint(f)%32)) + q&3
		R = 16
		S = D - R
		if 15 < uint32(S) {
			c = c + R
			D = S
			E = v
			F = Q
			G = e
			H = u
			I = s
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	return
}
func Fn17475(m *base.Module, l0 int32, l1 int32) {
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
		Z = *(*int32)(unsafe.Add(a, uint32((int32(uint32(d)>>7)&3|int32(uint32(d)>>8)&60)<<(uint(Q)%32))+uint32(_consts[94])))
		aa = *(*int32)(unsafe.Add(a, uint32(d&63<<(uint(Q)%32))+uint32(_consts[95])))
		ab = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d)>>13)&252)+uint32(_consts[96])))
		if P != 0 {
			q = 27
		} else {
			q = 26
		}
		R = int32(int64(d) | int64(l<<(uint(q)%32)))
		S = 48
		c = 2
		ac = *(*int32)(unsafe.Add(a, uint32((int32(uint32(d)>>21)&15|int32(uint32(R)>>22)&S)<<(uint(c)%32))+uint32(_consts[97])))
		r = Z | aa | ab | ac
		s = 16
		T = 268435455
		b = int32(uint32(n&T) >> (uint(p) % 32))
		t = 6
		ad = *(*int32)(unsafe.Add(a, uint32((int32(uint32(b)>>(uint(t)%32))&3|int32(uint32(b)>>7)&60)<<(uint(c)%32))+uint32(_consts[98])))
		ae = *(*int32)(unsafe.Add(a, uint32(b&63<<(uint(c)%32))+uint32(_consts[99])))
		af = *(*int32)(unsafe.Add(a, uint32((int32(uint32(b)>>13)&15|int32(uint32(b)>>14)&S)<<(uint(c)%32))+uint32(_consts[100])))
		U = int32(int64(b) | int64(n<<(uint(q)%32)))
		V = 20
		W = 1
		ag = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(V)%32))&224|(int32(uint32(b)>>(uint(V)%32))&W|int32(uint32(b)>>21)&t)<<(uint(c)%32))+uint32(_consts[101])))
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
func Fn18661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, J, K, k, L, N, t, O, d, P, Q, u, R, e, S, T int32
	var v, U, V, W, w, X, l, n, x, y, o, Y, Z, b, aa, ab int32
	var ac, z, A, f, c, ad, g, ae, af, B, C, ag, ah, ai, D, E int32
	var aj, ak, al, F, G, am, an, ao, p, q, h, r, H, ap, aq, ar int32
	var s, I, as, at, au, i, av int32
	j = 0
	J = Fn18662(m, l0, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		i = j
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto e
	}
	if l2 == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x != 0 {
		goto g
	}
	at = Fn18663(m, k, d, n, l, e, l1, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	i = at
b:
	return i
h:
	Fn15843(m, b, l2, 8983710, 595)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		return 0
	}
a:
	return 0
c:
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8983710, 269, 8777821)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 57, 129, t, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return 0
d:
	Fn14959(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14960(m, 8983710, 273, 8777821)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 57, 132, u, u)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return 0
e:
	Fn14959(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14960(m, 8983710, 277, 8777821)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 57, 140, v, v)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return 0
f:
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8983710, 281, 8777821)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 57, 105, w, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return 0
g:
	y = 1
	o = int32(uint32(n+y) >> (uint(y) % 32))
	Y = Fn18663(m, k, d, o, l, e, l1, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		i = j
		goto b
	}
	b = Fn15838(m, l2, 8983710, 590)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if b == 0 {
		i = j
		goto b
	}
	ab = Fn18663(m, x, d+n-o, o, l, e, b, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto h
	}
	z = l2 & 3
	A = 0
	if 4 <= uint32(l2) {
		goto i
	}
	q = A
j:
	h = l1 + q
	r = q + b
	H = z
k:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ar = ap ^ aq
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ar)
	s = 1
	I = H - s
	if I != 0 {
		h = h + s
		r = r + s
		H = I
		goto k
	}
l:
	Fn15843(m, b, l2, 8983710, 600)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	return 1
i:
	f = A
m:
	c = l1 + f
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	g = f + b
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	af = ad ^ ae
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(af)
	B = 1
	C = c + B
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g+B))))
	ai = ag ^ ah
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ai)
	D = 2
	E = c + D
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g+D))))
	al = aj ^ ak
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(al)
	F = 3
	G = c + F
	am = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g+F))))
	ao = am ^ an
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ao)
	p = f + 4
	if l2&-4 != p {
		f = p
		goto m
	}
	if z == 0 {
		goto l
	}
	q = p
	goto j
}
func Fn18690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	C = Fn18698(m, l2, l3, b+400, 132, c)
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
	t = Fn14824(m, E, F, 4, b+544, 133, o)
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
	K = Fn18698(m, l4, l5, b+400+c, 132-c, c)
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
	Fn15844(m, b+400, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn15431(m, e)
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
	h = Fn15730(m, N, O, P, Q)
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
	T = Fn15728(m, h, b+688, j, A, A, 23684552, b+766, 2, 8719818, b+400, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto p
	}
	W = Fn15729(m, h, l1, j, b+688, j, 23684552, b+766, 2, 8483440, b, p)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15844(m, b+688, j)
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
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8980145, 587, 8483404)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14961(m, 57, 158, 8409815, 0)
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
	Fn15844(m, b+688, j)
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
func Fn19380(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, b, v, T, U, V, W, X, Y, Z, aa, e, k, ab, l, ac int32
	var w, x, ad, y, ae, af, ag, ah, f, n, ai, o, aj, z, A, ak int32
	var B, al, am, an, ao, g, p, ap, q, aq, C, D, ar, E, as, at int32
	var au, av, h, r, aw, s, ax, F, G, ay, H, az, aA, aB, aC, i int32
	var t, aD, u, aE, I, J, aF, K, aG, aH, aI, d, L, N, O, aJ int32
	var aK, P, aL, aM, Q, R, aN, j int32
	var c int64
	S = m.G0
	b = S - 96
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if v == 0 {
		goto b
	}
	T = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(T)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 32
	if U&1 != 0 {
		goto f
	}
	Y = Fn15924(m, v, b+28, 50)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = aa
	k = 9159074
g:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	l = Fn15801(m, ab)
	a = m.M
	ac = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	w = Fn15801(m, ac)
	a = m.M
	if l != w {
		y = w
		goto h
	}
	x = 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ad != 0 {
		e = e + x
		k = k + x
		goto g
	}
	y = l
h:
	if l-y == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = ah
	n = 8415977
j:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	o = Fn15801(m, ai)
	a = m.M
	aj = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	z = Fn15801(m, aj)
	a = m.M
	if o != z {
		B = z
		goto k
	}
	A = 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ak != 0 {
		f = f + A
		n = n + A
		goto j
	}
	B = o
k:
	if o-B == 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = ao
	p = 8740530
m:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	q = Fn15801(m, ap)
	a = m.M
	aq = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	C = Fn15801(m, aq)
	a = m.M
	if q != C {
		E = C
		goto n
	}
	D = 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ar != 0 {
		g = g + D
		p = p + D
		goto m
	}
	E = q
n:
	if q-E == 0 {
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = av
	r = 9162254
p:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	s = Fn15801(m, aw)
	a = m.M
	ax = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	F = Fn15801(m, ax)
	a = m.M
	if s != F {
		H = F
		goto q
	}
	G = 1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ay != 0 {
		h = h + G
		r = r + G
		goto p
	}
	H = s
q:
	if s-H == 0 {
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = aC
	t = 8740550
s:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	u = Fn15801(m, aD)
	a = m.M
	aE = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	I = Fn15801(m, aE)
	a = m.M
	if u != I {
		K = I
		goto t
	}
	J = 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aF != 0 {
		i = i + J
		t = t + J
		goto s
	}
	K = u
t:
	if u-K != 0 {
		goto u
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+76))
	if aH != 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = 5
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	d = aI&-26 | 8
c:
	*(*uint8)(unsafe.Add(a, uint32(l0)+272)) = uint8(d)
b:
	L = 1
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if N == 0 {
		j = L
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0 + 273
	O = l0 + 528
	aJ = Fn15926(m, N, b+32, 255, O)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		j = L
		goto e
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	j = P
e:
	m.G0 = b + 96
	return j
d:
	j = 0
	goto e
u:
	Fn14959(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn14960(m, 8983315, 893, 8716321)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Q != 0 {
		goto v
	}
	R = 9139326
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	Fn14961(m, 57, 243, 8574181, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto d
f:
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8983315, 858, 8716321)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	Fn14961(m, 57, 242, 8477624, b+16)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto d
	}
a:
	return 0
i:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+76))
	if af != 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	d = ag & -30
	goto c
l:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+76))
	if am != 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = 2
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	d = an&-30 | 20
	goto c
o:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+76))
	if at != 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = 3
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	d = au&-30 | 12
	goto c
r:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+76))
	if aA != 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = 4
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	d = aB & -26
	goto c
v:
	R = Q
	goto w
}
func Fn20219(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, b, n, E, F, h, G, H, I, o, J, K, i, L, p, j int32
	var d, N, O, q, r, P, s, Q, R, S, T, t, U, c, u, V int32
	var v, W, w, x, y, e, z, A, X, Y, f, Z, aa, ab, B, ac int32
	var k, C, ad, l, g int32
	D = m.G0
	b = D - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	h = E + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	H = Fn20196(m, l0, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto e
	}
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(K)
	i = *(*int32)(unsafe.Add(a, uint32(n)+36))
	L = i - 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+26)) = uint16(L)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = p + j
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = i + p
	d = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = h + j + d
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	O = j + N + d
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(O)
	q = int32(*(*uint16)(unsafe.Add(a, uint32(h)+3)))
	r = q<<(uint(d)%32) | int32(uint32(q)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(r)
	P = base.I32_div_u_s(i-d, int32(6))
	if uint32(P) < uint32(r&65535) {
		goto f
	}
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = -1
	S = *(*int32)(unsafe.Add(a, uint32(n)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+34)))
	if T&32 == 0 {
		g = 0
		goto b
	}
	t = 0
	U = m.G0
	c = U - 16
	m.G0 = c
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	if u == t {
		l = t
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	v = *(*int32)(unsafe.Add(a, uint32(V)+40))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if W != 0 {
		goto g
	}
	w = -5
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	e = x + y
	z = 0
i:
	A = 75423
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = X | Y<<8
	if uint32(f) < uint32(u<<1+y) {
		k = A
		goto c
	}
	if v+w < f {
		k = A
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aa = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, l0, f+x)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if v < aa+f {
		goto j
	}
	B = z + 1
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	if uint32(B) < uint32(ac) {
		e = e + 2
		z = B
		goto i
	}
	l = 0
d:
	m.G0 = c + 16
	g = l
b:
	m.G0 = b + 32
	return g
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75460
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8645452
	o = 11
	Fn19851(m, o, 9005116, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = o
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 75474
	*(*int32)(unsafe.Add(a, uint32(b))) = 8645452
	s = 11
	Fn19851(m, s, 9005116, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = s
	goto b
g:
	w = -4
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = 8645452
	C = 11
	Fn19851(m, C, 9005116, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = C
	goto d
j:
	k = 75428
	goto c
}
func Fn20447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn19917(m, l0, 8539289, b)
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
	Fn19857(m, ac, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	s = f
e:
	Fn19858(m, u, l2)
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
	h = Fn20597(m, l0, l3, n, y)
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
	T = Fn20508(m, S, c, h)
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
	P = Fn20442(m, O, h)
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 14084
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14085
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	aa = Fn20461(m, b+20, l3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+220)) = uint8(D)
	goto p
}
func Fn20499(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn20698(m, l0, l1)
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
	T = Fn20461(m, l0, h)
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
func Fn20579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var f, C, t, k, u, D, v, l, w, E, b, c, F, g, h, G int32
	var H, I, J, K, L, N, O, P, Q, x, n, i, e, o, R, S int32
	var j, T, y, p, U, V, W, X, d, q, Y, z, Z, aa, r, A int32
	var B, s, ab int32
	_ = V
	f = l2
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if C == 1 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if u == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+16))
	v = -1
	l = D + 12
h:
	w = v + 1
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	if u != E {
		v = w
		l = l + 16
		goto h
	}
	b = w
i:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l4 < 0 {
		goto j
	}
	g = l4
k:
	*(*int32)(unsafe.Add(a, uint32(l6))) = g
	h = g + 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if G&128 != 0 {
		goto c
	}
	if l5 != 0 {
		goto l
	}
m:
	Fn20478(m, l0, g, b, l1, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l7))) = h
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto n
	}
	n = l3
	i = 0
	e = x
o:
	o = i + h
	R = int32(*(*uint16)(unsafe.Add(a, uint32(e)+55)))
	if R&3 != 2 {
		j = n
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if S&128 == 0 {
		j = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = o
	j = 0
d:
	if l5 != 0 {
		goto p
	}
q:
	y = *(*int32)(unsafe.Add(a, uint32(e)+44))
	p = *(*int32)(unsafe.Add(a, uint32(c)+108))
	U = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if U <= p {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = p + 1
	X = *(*int32)(unsafe.Add(a, uint32(c)+104))
	d = X + p*20
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(q)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(q)
s:
	Fn20577(m, l0, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if z <= 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aa = j & 255
	*(*uint16)(unsafe.Add(a, uint32(Z+z*20-18))) = uint16(aa)
e:
	r = i + 1
	A = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if A != 0 {
		n = j
		i = r
		e = A
		goto o
	}
	B = r
	s = r + h
t:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ab < s {
		goto u
	}
v:
	return B
f:
	t = -999
	*(*int32)(unsafe.Add(a, uint32(l7))) = t
	*(*int32)(unsafe.Add(a, uint32(l6))) = t
	return 0
g:
	b = -32768
	goto i
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	g = F
	goto k
c:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k)+95)))
	if J != 0 {
		goto b
	}
	if b == 1 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K+b<<4)+4))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	if N == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn20637(m, l0, b, O, base.B2i32(f == 116), P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if H == 0 {
		goto c
	}
	goto m
a:
	return 0
n:
	B = 0
	s = h
	goto t
p:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i+(l5+1)))))
	if T == 0 {
		goto e
	}
	goto q
r:
	V = Fn20060(m, c, f, o, y, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = s
	goto v
}
func Fn20638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, o, p, e, y, z, A, B, q, c, r, f, j, C, k int32
	var D, E, l, s, t, u, F, G, g, d, H, I, J, K, L, N int32
	var O, P, Q, R, h, S, T, U, V, i, n, W, X, Y, Z, v int32
	var aa, ab, ac, ad, ae, w, af, ag int32
	_ = P
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o <= 0 {
		goto g
	}
	p = o - 1
	e = *(*int32)(unsafe.Add(a, uint32(b)+108))
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y <= e {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e + 1
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	q = 20
	c = B + e*q
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	f = e
d:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+8)))
	if j == 0 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if C != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if k == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if j <= D {
		goto i
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = E
	d = 0
e:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if H == 0 {
		goto j
	}
k:
	if d != 0 {
		goto l
	}
m:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	if K&32 == 0 {
		goto f
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if L&1 == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = base.I32_div_s(l2-N, int32(12))
	P = Fn20477(m, b, 97, l3, 1, O+2, l1, -5)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	if f != 0 {
		goto n
	}
o:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if x < af {
		goto p
	}
q:
	return
g:
	f = 0
	goto d
h:
	z = Fn20060(m, b, 20, p, 0, l3)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		f = z
		goto d
	}
a:
	return
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(k+j<<4-8)))
	if t == s {
		g = l
		d = s
		goto e
	}
	u = 0
	F = Fn20498(m, l, t, u, u)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = l
	d = F
	goto e
j:
	Fn20479(m, l0, d, l3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto k
l:
	Fn19857(m, g, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto m
f:
	R = int32(*(*int8)(unsafe.Add(a, uint32(l2)+5)))
	if R < 66 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	S = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if S <= h {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h + 1
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = V + h*20
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(i))) = 98
	n = h
s:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+87)))
	if X != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if n < 0 {
		goto t
	}
	v = n
u:
	Fn20051(m, b, Y+v*20, l2+5, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
r:
	T = Fn20060(m, b, 98, l3, 1, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	n = T
	goto s
t:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	v = Z - 1
	goto u
n:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+87)))
	if ad != 0 {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	w = ae + f*20
w:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ab
	goto o
v:
	w = 25702520
	goto w
p:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ag)+68)) = -1
	goto q
}
func Fn20678(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, i, d, s, e, t, O, u, v, w, x, b, y, P, Q, z int32
	var R, S, A, B, f, T, j, U, V, W, k, l, X, Y, C, D int32
	var Z, E, aa, F, ab, n, o, G, p, g, H, I, ac, ad, q, J int32
	var K, h, ae, r, af int32
	var L, N int64
	c = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if d != 0 {
		goto d
	}
	b = c
	y = c
e:
	if b < 2 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l2+b-1))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[102]))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[102]))))
	S = base.I32_rem_u_s(Q*3^R<<2^b, int32(127))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[103]))))
	if A == 0 {
		goto b
	}
	B = A
f:
	f = B & 255
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[104]))))
	if b != T {
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[105]))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[106]))))
	if z&223 != U {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[107]))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if V != W&223 {
		goto a
	}
	if b == 2 {
		goto g
	}
	k = l2 + 2
	l = j + 23762786
	L = base.I64_extend_i32_u(b) - 2
h:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if X != Y&223 {
		goto a
	}
	C = 1
	N = L - 1
	if N != 0 {
		k = k + C
		l = l + C
		L = N
		goto h
	}
g:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[108]))))
	E = Z
i:
	if y != 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	if E == 60 {
		n = i
		o = d
		G = c
		goto j
	}
c:
	aa = 34
	*(*uint8)(unsafe.Add(a, uint32(l0+i))) = uint8(aa)
	F = 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	n = i + F
	o = ab
	G = F
j:
	if o&255 != 0 {
		goto k
	}
	h = n
l:
	if G != 0 {
		goto m
	}
	r = h
n:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+r))) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	return
d:
	s = d
	e = c
o:
	t = s & 255
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[109]))))
	u = base.B2i32(t != 95) & base.B2i32(O&6 == 0)
	if u != 0 {
		goto p
	}
	v = e + 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l2+1+e))))
	if w != 0 {
		s = w
		e = v
		goto o
	}
	x = v
q:
	if 245 < uint32((d-58)&255) {
		goto c
	}
	b = x
	y = u
	goto e
p:
	x = e
	goto q
b:
	E = 60
	goto i
a:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[110]))))
	if D != 0 {
		B = D
		goto f
	}
	goto b
k:
	p = l2
	g = n
	H = o
r:
	*(*uint8)(unsafe.Add(a, uint32(l0+g))) = uint8(H)
	I = g + 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ac != 34 {
		goto s
	}
	ad = 34
	*(*uint8)(unsafe.Add(a, uint32(l0+I))) = uint8(ad)
	q = g + 2
t:
	J = p + 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if K != 0 {
		p = J
		g = q
		H = K
		goto r
	}
	h = q
	goto l
s:
	q = I
	goto t
m:
	ae = 34
	*(*uint8)(unsafe.Add(a, uint32(l0+h))) = uint8(ae)
	r = h + 1
	goto n
}
func Fn21055(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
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
	R = Fn20025(m, i, 0)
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
	W = Fn20025(m, g, 1)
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
	h = Fn19921(m, s+40, l2, base.I64_extend_i32_s(l3), t, t)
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
	Fn19925(m, j, h)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = Fn19916(m, ab, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = Fn19905(m, ae)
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
	u = Fn19915(m, b)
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
	am = Fn19916(m, k, u)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	n = am
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ap = Fn20025(m, ao, 1)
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
	d = Fn19881(m, 9246737, e)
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
	E = *(*int32)(unsafe.Add(a, _consts[111]))
	if E != 0 {
		goto p
	}
q:
	N = *(*int32)(unsafe.Add(a, _consts[112]))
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
	q = Fn19904(m, C, d, -1, 133, p, c, p)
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
	F = *(*int32)(unsafe.Add(a, _consts[113]))
	G = m.T0[F].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 25702016
	J = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = J - G
	K = 25702052
	L = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = L - 1
	goto q
i:
	Fn19920(m, f, l1)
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
	Fn19914(m, k, b)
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
func Fn21135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	b = Fn21093(m, l0, d+C<<37+1)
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
	Fn21031(m, u, 9280605, c+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[111]))
	if aa != 0 {
		goto n
	}
o:
	ai = *(*int32)(unsafe.Add(a, _consts[112]))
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
	H = *(*int32)(unsafe.Add(a, _consts[111]))
	if H != 0 {
		goto p
	}
q:
	Q = *(*int32)(unsafe.Add(a, _consts[112]))
	m.T0[Q].(func(*base.Module, int32))(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto i
p:
	I = *(*int32)(unsafe.Add(a, _consts[113]))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 25702016
	N = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = N - J
	O = 25702052
	P = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = P - 1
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
	Fn21031(m, q, 9280574, c)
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
	ab = *(*int32)(unsafe.Add(a, _consts[113]))
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 25702016
	af = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = af - ac
	ag = 25702052
	ah = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = ah - 1
	goto o
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = b
	w = 0
	goto s
t:
	x = f
	goto u
}
func Fn22014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	G = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[116])))
	p = G
k:
	if l1 == 0 {
		goto d
	}
	if 4294967293 < uint32(l2-258) {
		goto d
	}
	q = 9355702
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
		h = 8607341
		goto f
	case 1:
		i = 8449146
		goto g
	case 2:
		k = 8841696
		goto h
	case 3:
		goto l
	default:
		c = 8640629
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
	u = 8640633
	if r != 3 {
		l = u
		goto i
	}
	v = (t + 2) & 255
	if 69 < uint32(v) {
		l = u
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[117])))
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
	y = 9073400
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	z = b + 48
	N = Fn21616(m, z, 1024, 9337514, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	Fn21446(m, g, 0, z, N)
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
	Fn21446(m, g, A, l3, l4)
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
	E = Fn21616(m, b+1072, o, 9227701, b+o)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		p = b + 1072
		goto k
	}
c:
	return
l:
	k = 8996472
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
	s = 8640610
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
		f = 8970548
		goto b
	}
	d = h
	e = 0
	f = 8848265
	goto b
s:
	d = i
	e = 0
	f = 8848265
	goto b
t:
	K = *(*int32)(unsafe.Add(a, uint32(j&127<<2)+uint32(_consts[118])))
	s = K
	goto u
m:
	w = 0
	x = 8848265
	goto n
o:
	y = 9018713
	goto p
q:
	A = 6
	goto r
}
func Fn22069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	H = Fn27941(m, l2, 0, l3)
	a = m.M
	if H != 0 {
		goto g
	}
	v = Fn22113(m, l2, l3)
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
	Fn21450(m, l0, 8557762, c+16)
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
	C = Fn27955(m, d)
	a = m.M
	if C == l3 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d
	Fn21447(m, l0, 9220444, c - -64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	b = p
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	Fn21447(m, l0, 9220280, c+32)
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
	Fn21450(m, l0, 9263838, c+48)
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
	Fn21450(m, l0, 9216288, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	b = i
	goto a
g:
	Fn21447(m, l0, 9220377, 0)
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
	Fn21450(m, l0, 9224991, c)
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
	Fn21450(m, l0, 9218517, 0)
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
func Fn22536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15214
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15213
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15212
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15211
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15210
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15209
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15208
	goto a
n:
	return
}
func Fn22547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15225
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15224
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15223
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15222
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15221
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15220
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15219
	goto a
n:
	return
}
func Fn22551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15236
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15235
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15234
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15233
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15232
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15231
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+96))) = 15230
	goto a
n:
	return
}
func Fn22601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	y = *(*int32)(unsafe.Add(a, uint32(aj&3<<(uint(u)%32))+uint32(_consts[119])))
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
func Fn22655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn22662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn23037(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ab, c, v, d, w, x, y, z, A, ac, B, g, l, ad, C, h int32
	var D, n, ae, af, ag, E, F, G, H, I, ah, J, i, o, ai, K int32
	var j, L, aj, ak, b, N, al, O, am, e, an, P, Q, R, S, T int32
	var ao, U, k, p, ap, V, f, aq, ar, W, as, at, q, au, av, X int32
	var aw, ax, r, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, s, aJ int32
	var aK, aL, t, aM, aN, aO, Y, Z, aP, aa, u, aQ, aR, aS, aT int32
	_, _ = az, aC
	ab = m.G0
	c = ab - 16
	m.G0 = c
	if l0 == l1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	if 0 < v {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		goto i
	}
j:
	b = l0 + 16
	N = Fn23038(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G0
	e = am - 80
	m.G0 = e
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < an {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = -1
	if O == 0 {
		goto c
	}
k:
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = e + 76
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = R + 1
	T = *(*int32)(unsafe.Add(a, uint32(P)+28))
	if T <= S {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	U = 12
	k = ao + R*U + U
	p = S
m:
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 <= ap {
		goto n
	}
	V = p + 1
	if V < T {
		k = k + 12
		p = V
		goto m
	}
	f = 0
d:
	if f == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = Fn25405(m, 64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if W == 0 {
		goto o
	}
	q = Fn26640(m, W, aq)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if av <= 0 {
		goto p
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	m.T0[aG].(func(*base.Module, int32))(m, q)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
c:
	m.G0 = e + 80
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 < aI {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y != 0 {
		goto u
	}
e:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aa == 0 {
		goto b
	}
	u = Fn25532(m, aa)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	if u == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+4)))
	if aS == 0 {
		goto b
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if aT != 0 {
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
b:
	m.G0 = c + 16
	return
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = c + 12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = y + 1
	A = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if A <= z {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	B = 12
	g = ac + y*B + B
	l = z
w:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 <= ad {
		goto x
	}
	C = l + 1
	if C < A {
		g = g + 12
		l = C
		goto w
	}
	h = 0
g:
	if h != 0 {
		goto y
	}
z:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if L != 0 {
		goto A
	}
B:
	Fn24872(m, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto j
v:
	h = 0
	goto g
x:
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	h = g
	goto g
y:
	D = h
C:
	n = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if n != 0 {
		goto D
	}
E:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = c + 12
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = G + 1
	I = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if I <= H {
		goto F
	}
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	J = 12
	i = ah + G*J + J
	o = H
G:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 <= ai {
		goto H
	}
	K = o + 1
	if K < I {
		i = i + 12
		o = K
		goto G
	}
	j = 0
h:
	if j != 0 {
		D = j
		goto C
	}
	goto z
D:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	m.T0[af].(func(*base.Module, int32))(m, n)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		goto E
	}
a:
	return
F:
	j = 0
	goto h
H:
	*(*int32)(unsafe.Add(a, uint32(F))) = o
	j = i
	goto h
A:
	Fn26371(m, L)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto B
l:
	f = 0
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(Q))) = p
	f = k
	goto d
o:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < at {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	goto c
p:
	X = Fn26640(m, e+12, ar)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	r = Fn25405(m, 64)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if r != 0 {
		goto I
	}
J:
	Fn26378(m, ax, r, q, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn26647(m, X)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if aE <= 0 {
		goto k
	}
	goto c
I:
	az = Fn26640(m, r, X)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto J
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	m.T0[aK].(func(*base.Module, int32))(m, s)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto r
s:
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	m.T0[aN].(func(*base.Module, int32))(m, t)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto t
u:
	Z = Fn24246(m, Y)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	if Z == 0 {
		goto f
	}
	goto e
	goto e
}
func Fn23574(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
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
	T = Fn26658(m, l0, base.I32_extend8_s(e)+48)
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
	ae = Fn26658(m, l0, base.I32_extend8_s(g)+48)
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
	C = Fn26628(m, l0, b+8, 0, 1)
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
	F = Fn26628(m, l0, b+10, 0, 1)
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
	K = Fn26628(m, l0, b+12, 0, 1)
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
	W = Fn26628(m, l0, b+14, 0, 1)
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
func Fn23818(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aF = Fn26644(m, l1, l2, V, b+14, V, 1)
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
	aP = Fn26644(m, l1, l2+ak, al, b+14, al, 1)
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
	av = Fn26644(m, l0, x, z, 23912218, 0, -1)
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
	aS = Fn26684(m, l1, l2, t, l0, t, an)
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
	K = 23912214
	f = Fn26892(m, 23912214)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23912214
	if base.I32_extend8_s(d) != 0 {
		goto w
	}
	U = 0
	aC = Fn26644(m, l1, l2, U, 23912222, U, -1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23912222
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
	aL = Fn26644(m, l1, aa, af, b+14, af, ae)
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
	aJ = Fn26644(m, l1, aa, ad, 23912222, ad, -1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23912222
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
func Fn24518(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	G = Fn25405(m, 824)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	if G == 0 {
		goto q
	}
	l = Fn24281(m, G, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	Fn25951(m, g)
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
	ar = Fn24299(m, aq, e, e+56)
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
func Fn25347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var g, P, v, Q, d, R, w, h, p, i, x, y, S, T, e, U int32
	var z, j, b, A, k, c, V, B, l, C, D, q, W, E, X, Y int32
	var F, r, G, H, s, I, J, K, Z, n, f, aa, t, u, ab, ac int32
	var ad, L, N, ae, o, O int32
	g = 0
	P = *(*int32)(unsafe.Add(a, uint32(l6)))
	if P <= g {
		goto d
	}
	O = 0
e:
	return O
d:
	v = 0
	Q = m.G0
	d = Q - 224
	m.G0 = d
	R = *(*int32)(unsafe.Add(a, uint32(l6)))
	if v < R {
		o = g
		goto a
	}
	w = 1
	if 0 < l3 {
		goto f
	}
	N = g
g:
	if l5 == 0 {
		o = w
		goto a
	}
	Fn25420(m, l5, l1-l0, N)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	o = w
a:
	m.G0 = d + 224
	O = o
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 8
	o = 0
	goto a
f:
	h = v
	p = g
i:
	i = l3 - h
	if 1073741823 <= i {
		goto j
	}
	x = i << 1
k:
	if i < 715827882 {
		goto l
	}
	y = x
m:
	S = *(*int32)(unsafe.Add(a, uint32(l4)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	e = m.T0[T].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l4, 4, y, d+16, 200, d+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z - 3
	if z < 4 {
		goto n
	}
	j = h
	b = 0
o:
	A = 1
	k = j + A
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l2+j<<(uint(A)%32)))))
	if c&64512 != 55296 {
		goto p
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l2+k<<1))))
	B = V + c<<10
	l = B - 56613888
	C = j + 2
	if 56679423 < uint32(B) {
		goto q
	}
	D = C
	q = l
r:
	W = int32(uint32(q)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(b+e))) = uint8(W)
	F = D
	r = q
	G = b + 1
s:
	H = F
	s = G
	I = r
	J = int32(uint32(r)>>6)&63 | -128
t:
	K = s + e
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(J)
	Z = I&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(K+1))) = uint8(Z)
	n = H
	f = s + 2
u:
	if n < l3 {
		goto v
	}
c:
	if p^2147483647 < f {
		goto h
	}
	t = n
	u = f
w:
	ab = *(*int32)(unsafe.Add(a, uint32(l4)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	m.T0[ac].(func(*base.Module, int32, int32, int32))(m, l4, e, u)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	L = u + p
	if t < l3 {
		h = t
		p = L
		goto i
	}
	N = L
	goto g
j:
	x = 2147483647
	goto k
l:
	y = i * 3
	goto m
b:
	return 0
n:
	t = h
	u = 0
	goto w
q:
	E = b + e
	X = int32(uint32(l)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(X)
	Y = int32(uint32(l)>>12)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(E+1))) = uint8(Y)
	F = C
	r = l
	G = b + 2
	goto s
p:
	if uint32(c) <= 127 {
		goto x
	}
	if 2047 < uint32(c) {
		goto y
	}
	H = k
	s = b
	I = c
	J = int32(uint32(c)>>6) | -64
	goto t
x:
	*(*uint8)(unsafe.Add(a, uint32(b+e))) = uint8(c)
	n = k
	f = b + 1
	goto u
y:
	D = k
	q = c
	goto r
v:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f < aa {
		j = n
		b = f
		goto o
	}
	goto c
	goto c
}
func Fn25366(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn25994(m, I, q, 8, 17417, J, 0, l2)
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
	aa = Fn27942(m, x, y, k)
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
	Fn25974(m, l1, 0, ah, l2)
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
	Fn25407(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	D = Fn25405(m, g)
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
func Fn26136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	if o != 17867 {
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
	Fn26135(m, l0, b+2056, l1+f<<1, b+2052, r, b+2060)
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
	S = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = i
	G = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	T = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, _consts[123]))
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
	N = Fn27955(m, l3)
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
	Fn26135(m, l0, b+2056, b+2048, b+2052, r, b+2060)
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
func Fn26197(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, b, t, L, N, u, g, h, c, O, P, v, i, e, j, w int32
	var x, d, Q, R, y, k, l, z, A, S, T, U, B, V, n, f int32
	var o, p, C, D, E, q, F, W, X, r, G, H, I, Y, s, J int32
	K = m.G0
	b = K - 16
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < t {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(g) {
		goto a
	}
	h = u
	c = g
f:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(P) < uint32(O) {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(X) < uint32(W) {
		goto a
	}
	J = 15
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
a:
	m.G0 = b + 16
	return
c:
	J = 0
	goto h
b:
	if s != 11 {
		goto a
	}
	goto c
e:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+36)) = uint8(N)
	s = t
	goto b
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(H)+36)) = uint8(f)
	if base.I32_extend8_s(f) <= 0 {
		s = G
		goto b
	}
	I = f & 255
	if I != 0 {
		goto i
	}
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = Y
	goto b
k:
	if D == 65534 {
		goto l
	}
	r = 12
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	G = r
	goto d
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(v)+36)))
	if i != 0 {
		goto n
	}
	U = Fn26198(m, l0, l1)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = V
	f = B - c
	o = U
	p = B
	C = c
o:
	if 0 < n {
		G = n
		goto d
	}
	D = o & 65535
	if 65533 < uint32(D) {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E + 2
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q != 0 {
		goto p
	}
q:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(p) < uint32(F) {
		h = F
		c = p
		goto f
	}
	goto a
n:
	e = base.I32_extend8_s(i)
	if e != 0 {
		goto r
	}
s:
	j = b + 13 + e
	w = 3 - e
	x = h - c
	if uint32(w) < uint32(x) {
		goto t
	}
	d = x
u:
	if d != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 13
	Q = Fn26198(m, l0, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = c + (R - j)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	k = d + i
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 11 {
		goto x
	}
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+36)) = uint8(T)
	n = z
	f = k
	o = Q
	p = y
	C = b + 13
	goto o
r:
	base.MemoryCopy(m, b+13, v+37, e)
	goto s
t:
	d = w
	goto u
v:
	base.MemoryCopy(m, j, c, d)
	goto w
x:
	*(*uint8)(unsafe.Add(a, uint32(l)+36)) = uint8(k)
	A = base.I32_extend8_s(k)
	if A != 0 {
		goto y
	}
z:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S
	goto c
y:
	base.MemoryCopy(m, l+37, b+13, A)
	goto z
p:
	*(*int32)(unsafe.Add(a, uint32(q))) = c - g
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q + 4
	goto q
l:
	r = 10
	goto m
i:
	base.MemoryCopy(m, H+37, C, I)
	goto j
}
func Fn26342(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var as, b, d, at, au, av, I, J, aw, h, ax, c, K, ay, az, aA int32
	var i, aB, L, aC, aD, N, O, P, w, e, x, j, Q, y, R, S int32
	var n, o, T, U, aE, p, V, z, W, X, A, f, B, k, Y, C int32
	var Z, aa, q, r, ab, ac, aF, ad, aG, D, aH, ae, af, ag, E, g int32
	var F, l, ah, G, ai, aj, s, t, ak, al, aI, u, aJ, aK, am, an int32
	var v, aL, aM, aN, aO, aP, aQ, ao, aR, aS, aT, ap, aU, H, aV, aW int32
	var aX, aY, aq, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var ar int64
	_, _, _, _ = az, aO, aS, a4
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < as {
		goto e
	}
	b = l0 + 80
l:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if at == d {
		goto m
	}
	I = 58
	J = Fn27947(m, d, I)
	a = m.M
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aw == I {
		goto n
	}
	h = 0
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	if h == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h + 1
	c = h - d
i:
	if c == 0 {
		goto j
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = K
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(K)
	az = Fn25397(m, b, d, c, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aB = Fn27955(m, i)
	a = m.M
	L = Fn27943(m, i, 47, aB+1)
	a = m.M
	aC = base.B2i32(c < 4)
	if c < 4 {
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+192)))
	if aD == 0 {
		goto b
	}
	N = i + c - 4
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if P == 0 {
		goto q
	}
	w = N + 1
	e = O
	x = 3
	j = P
r:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if j != Q {
		n = e
		o = j
		goto f
	}
	if Q == 0 {
		n = e
		o = j
		goto f
	}
	if x == 0 {
		n = e
		o = j
		goto f
	}
	y = 1
	R = e + y
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if S != 0 {
		w = w + y
		e = R
		x = x - y
		j = S
		goto r
	}
	n = R
	o = 0
f:
	T = n
	U = o
s:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if U-aE != 0 {
		goto b
	}
	if L != 0 {
		goto t
	}
	p = i
u:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if z == 0 {
		goto v
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if W == 0 {
		goto w
	}
	X = 1
	A = p + X
	f = V
	B = z - X
	k = W
x:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if k != Y {
		q = f
		r = k
		goto g
	}
	if Y == 0 {
		q = f
		r = k
		goto g
	}
	if B == 0 {
		q = f
		r = k
		goto g
	}
	C = 1
	Z = f + C
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aa != 0 {
		A = A + C
		f = Z
		B = B - C
		k = aa
		goto x
	}
	q = Z
	r = 0
g:
	ab = q
	ac = r
y:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	ad = ac - aF
z:
	if ad != 0 {
		goto b
	}
	aG = Fn27955(m, p)
	a = m.M
	if aG == z+4 {
		goto k
	}
b:
	D = i + c
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(D-1))))
	if aH != 47 {
		goto A
	}
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	ao = 1
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	aS = Fn25397(m, b, aQ+ao, aR-ao, l1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ap == 0 {
		goto k
	}
	if 5 <= ap {
		goto C
	}
D:
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	a4 = Fn25397(m, b, base.I32_wrap_i64(ar), base.I32_wrap_i64(int64(uint64(ar)>>32)), l1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	return a6
e:
	return 0
j:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a7 != 0 {
		goto l
	}
	goto e
m:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = au
	av = Fn27955(m, d)
	a = m.M
	c = av
	goto i
n:
	h = J
	goto o
p:
	ax = Fn27955(m, d)
	a = m.M
	c = ax
	goto i
a:
	return 0
q:
	T = O
	U = 0
	goto s
t:
	p = L + 1
	goto u
v:
	ad = 0
	goto z
w:
	ab = V
	ac = 0
	goto y
A:
	if aC == 0 {
		goto E
	}
F:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if u == 0 {
		goto c
	}
	if c <= u {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	aK = Fn27948(m, D-u, aJ)
	a = m.M
	if aK != 0 {
		goto c
	}
	am = c - u
	an = 0
	if an < am {
		goto G
	}
	v = an
H:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v < aL {
		goto I
	}
c:
	aO = Fn25400(m, b, 47, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto B
E:
	ae = D - 4
	af = 8495642
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if ag == 0 {
		goto J
	}
	E = ae + 1
	g = af
	F = 3
	l = ag
K:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if l != ah {
		s = g
		t = l
		goto h
	}
	if ah == 0 {
		s = g
		t = l
		goto h
	}
	if F == 0 {
		s = g
		t = l
		goto h
	}
	G = 1
	ai = g + G
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aj != 0 {
		E = E + G
		g = ai
		F = F - G
		l = aj
		goto K
	}
	s = ai
	t = 0
h:
	ak = s
	al = t
L:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if al-aI == 0 {
		goto j
	}
	goto F
J:
	ak = af
	al = 0
	goto L
G:
	v = am
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(aM+v))) = uint8(aN)
	goto c
C:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aU {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if H <= 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+H-1))))
	if aW == 47 {
		goto d
	}
	aX = Fn25396(m, b, H+2, 0, l1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	a0 = 47
	*(*uint8)(unsafe.Add(a, uint32(aq+aZ))) = uint8(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(a1+a2))) = uint8(a3)
d:
	goto D
}
func Fn26502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, ah, j, ai, A, k, g, l, B, C, D, n, o, E, F, G int32
	var c, p, H, b, aj, q, r, s, I, J, K, h, d, t, L, u int32
	var v, N, O, P, Q, R, S, T, w, i, x, U, V, W, y, z int32
	var X, Y, Z, aa, ab, ac, ad, ae, ak, af, al, ag, e int32
	f = 0
	ah = m.G0
	j = ah - 16
	m.G0 = j
	if l2&-3 != 0 {
		goto d
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch ai {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	if l4 != 0 {
		goto b
	}
	e = 0
a:
	m.G0 = j + 16
	return e & 65535
b:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ag)
	e = ag
	goto a
d:
	if l4 != 0 {
		goto b
	}
	e = 0
	goto a
f:
	O = l0 + 12
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	Q = 1
	R = O + P<<(uint(Q)%32)
	S = R + Q
	T = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if T == 0 {
		goto g
	}
	w = S
	i = l3
	x = l4
	U = T
	V = f
h:
	if x&65535 != 0 {
		goto i
	}
	y = i
	z = 0
j:
	X = 1
	Y = V + X
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aa = w + X
	if Z != 0 {
		w = aa
		i = y
		x = z
		U = Z
		V = Y
		goto h
	}
	ab = y
	ac = z
	ad = aa
	ae = Y
k:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = 0
	al = Fn26505(m, O, P, ad, l1-ak, j, af, af, ab, ac&65535)
	a = m.M
	e = al + ae
	goto a
e:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if A == 0 {
		goto l
	}
	k = l0 + 13
	g = l3
	l = l4
	B = A
	C = f
m:
	if l&65535 != 0 {
		goto n
	}
	n = g
	o = 0
o:
	E = 1
	F = C + E
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if G != 0 {
		k = k + E
		g = n
		l = o
		B = G
		C = F
		goto m
	}
	c = n
	p = o
	H = F
p:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if uint32(b) < uint32(p&65535) {
		goto q
	}
r:
	if b == 0 {
		goto c
	}
	q = p & 65535
	if b&1 == 0 {
		goto s
	}
	r = b - 1
	if uint32(r) < uint32(q) {
		goto t
	}
u:
	J = int32(uint32(l1) >> 4)
	K = r
v:
	if b == 1 {
		goto c
	}
	h = J
	d = K
w:
	if uint32(d-1) < uint32(q) {
		goto x
	}
y:
	u = d - 2
	if uint32(u) < uint32(q) {
		goto z
	}
A:
	if u != 0 {
		h = int32(uint32(h) >> 8)
		d = u
		goto w
	}
c:
	e = b + H
	goto a
l:
	c = l3
	p = l4
	H = f
	goto p
n:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(B)
	D = 1
	n = g + D
	o = l - D
	goto o
q:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(c+b))) = uint8(aj)
	goto r
s:
	J = l1
	K = b
	goto v
t:
	s = l1 & 15
	if uint32(s) < 10 {
		goto B
	}
	I = s + 55
C:
	*(*uint8)(unsafe.Add(a, uint32(c+r))) = uint8(I)
	goto u
B:
	I = s | 48
	goto C
x:
	t = h & 15
	if uint32(t) < 10 {
		goto D
	}
	L = t + 55
E:
	*(*uint8)(unsafe.Add(a, uint32(c+d-1))) = uint8(L)
	goto y
D:
	L = t | 48
	goto E
z:
	v = int32(uint32(h)>>4) & 15
	if uint32(v) < 10 {
		goto F
	}
	N = v + 55
G:
	*(*uint8)(unsafe.Add(a, uint32(c+d-2))) = uint8(N)
	goto A
F:
	N = v | 48
	goto G
g:
	ab = l3
	ac = l4
	ad = S
	ae = f
	goto k
i:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(U)
	W = 1
	y = i + W
	z = x - W
	goto j
}
func Fn26812(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, C, b, l, w, D, x, E, F, G, y, H, I, J, K, d int32
	var z, L, N, O, P, Q, R, S, T, U, V, A, e, n, W, f int32
	var X, g, Y, Z, o, p, q, aa, ab, ac, h, r, ad, i, ae, j int32
	var af, ag, s, t, ah, ai, aj, k, u, ak, c, al, am, an, ao, ap int32
	var B int64
	_, _, _, _, _ = E, T, Z, ag, ao
	v = 0
	C = m.G0
	b = C - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	l = b + 80
	w = 8641403
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	D = Fn27955(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = D
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(x)
	B = *(*int64)(unsafe.Add(a, uint32(l)))
	E = Fn25397(m, l0, base.I32_wrap_i64(B), base.I32_wrap_i64(int64(uint64(B)>>32)), b+92)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	if G != 0 {
		goto d
	}
e:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = 24317104
	r = 24325632
f:
	ad = base.I32_div_s((r-h)>>2, int32(4))
	i = h + ad<<3
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	j = Fn27948(m, ac, ae+24312192)
	a = m.M
	if j == 0 {
		goto g
	}
	ag = base.B2i32(j < 0)
	if j < 0 {
		goto h
	}
	s = i + 8
i:
	if j < 0 {
		goto j
	}
	t = r
k:
	if uint32(s) < uint32(t) {
		h = s
		r = t
		goto f
	}
b:
	m.G0 = b + 96
	return
a:
	return
c:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = u
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(u)
	c = b + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k == u {
		goto l
	}
	al = Fn27955(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = al
m:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = Fn25397(m, l0, am, an, b+92)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
n:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if ah == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn25407(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
d:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 33
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	J = Fn25397(m, b+24, H, I, b+92)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = b + 16
	z = 9005075
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	L = Fn27955(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = Fn25397(m, J, N, O, b+92)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	S = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	T = Fn25397(m, P, R, S, b+92)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if 0 < V {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = 24317104
	n = 24325632
o:
	W = base.I32_div_s((n-e)>>2, int32(4))
	f = e + W<<3
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	g = Fn27948(m, A, X+24312192)
	a = m.M
	if g == 0 {
		goto p
	}
	Z = base.B2i32(g < 0)
	if g < 0 {
		goto q
	}
	o = f + 8
r:
	if g < 0 {
		goto s
	}
	p = n
t:
	if uint32(o) < uint32(p) {
		e = o
		n = p
		goto o
	}
	q = v
u:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if aa != 0 {
		goto v
	}
w:
	if q != 0 {
		k = q
		goto c
	}
	goto e
p:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	q = Y + 24316512
	goto u
q:
	o = e
	goto r
s:
	p = f
	goto t
v:
	Fn25407(m, A)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto w
g:
	af = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k = af + 24316512
	goto c
h:
	s = h
	goto i
j:
	t = i
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto m
}
