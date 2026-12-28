//go:build !arm64 && !amd64

package p153

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p152"
	"math"
	"unsafe"
)

func Fn185(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, w, b, g, x, h, y, z, n, A, B, i, C, D, o, E int32
	var F, j, G, H, p, I, J, k, K, L, q, N, O, e, f, r int32
	var s, t, u, P, Q, l, R, v, c, S, T, U, V int32
	var W, X, Y, Z int64
	d = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g-5) <= 4294967292 {
		goto e
	}
	h = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 4 {
		goto f
	}
	n = 1
	A = Fn9548(m, h, b+12, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		e = h
		f = n
		goto c
	}
g:
	i = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C == 4 {
		goto h
	}
	o = 2
	E = Fn9548(m, i, b+8, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		e = i
		f = o
		goto c
	}
i:
	if g == 2 {
		goto b
	}
	j = l0 + 80
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if G == 4 {
		goto j
	}
	p = 3
	I = Fn9548(m, j, b+4, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		e = j
		f = p
		goto c
	}
k:
	if g != 4 {
		goto b
	}
	k = l0 + 96
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if K == 4 {
		goto l
	}
	q = 4
	N = Fn9548(m, k, b, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto b
	}
	e = k
	f = q
c:
	r = e
	s = f
	t = 9
m:
	u = 0
	Fn9525(m, t, s, u, u, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
n:
	m.G0 = b + 16
	return
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = Fn83(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = l - 8
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	if c == 0 {
		goto o
	}
	W = int64(*(*int32)(unsafe.Add(a, uint32(b))))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = W
	X = int64(*(*int32)(unsafe.Add(a, uint32(b)+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = X
	Y = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = Y
	Z = int64(*(*int32)(unsafe.Add(a, uint32(b)+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Z
	Fn338(m, c, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn341(m, V)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	goto n
e:
	Fn9524(m, 2, 4)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		r = d
		s = d
		t = 1
		goto m
	}
a:
	return
f:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	goto g
h:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	goto i
j:
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	goto k
l:
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	goto b
o:
	S = *(*int32)(unsafe.Add(a, uint32(l)+16))
	Fn146(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, e, d, f, g, h, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, i, A, B, C, D, E, F, j, k, G, H, I int32
	var J, K, L, N, c int32
	var O, P int64
	_, _, _ = o, w, A
	l = m.G0
	b = l - 272
	m.G0 = b
	e = b + 48
	base.MemoryFill(m, e, int32(0), int32(224))
	d = l1 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if f != 0 {
		goto e
	}
	g = 9748244
f:
	h = Fn286(m, b+36, b+44, e, b+40, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	if uint32(h-360000) <= 4294247296 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if t == 0 {
		goto h
	}
	if l2 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	i = 0
	A = Fn11843(m, l2, i, 9232907, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = i
b:
	m.G0 = b + 272
	return c
e:
	g = f
	goto f
a:
	return 0
g:
	if l2 != 0 {
		goto j
	}
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn9438(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 0
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	o = Fn11843(m, l2, 0, 9232936, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto k
l:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if C != 1 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if D != 2 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9438(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	switch k - j {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn9438(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = 1
	goto b
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if v == 0 {
		goto l
	}
	if l2 != 0 {
		goto p
	}
q:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = 0
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	w = Fn11843(m, l2, 0, 9232907, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto q
i:
	c = 0
	goto b
n:
	P = int64(*(*int32)(unsafe.Add(a, uint32(b)+104)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	H = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	J = Fn9494(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J
	goto c
m:
	O = int64(*(*int32)(unsafe.Add(a, uint32(b)+104)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	goto c
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	goto c
}
func Fn347(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var h, i, c, j, r, k, s, l, n, b, e, t, A, f, u, v int32
	var w, o, g, x, p, B, q, C, y, D, E int32
	var d, z, F int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 245 < uint32((i-58)&255) {
		l = h
		n = i
		goto b
	}
	c = h + 1
	j = i
c:
	r = j & 255
	switch r - 43 {
	case 0, 2:
		goto d
	case 1:
		goto e
	default:
	}
	if r == 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	s = c + 1
	if uint32((k-58)&255) < 246 {
		c = s
		j = k
		goto c
	}
	l = s - 1
	n = k
b:
	b = l + 1
	e = n
	d = 1
g:
	t = e & 255
	switch t - 43 {
	case 0, 2:
		goto h
	default:
	}
	if 245 < uint32((e-58)&255) {
		goto i
	}
	f = b
	u = e
j:
	if u&255 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	w = f + 1
	if uint32((v-58)&255) < 246 {
		f = w
		u = v
		goto j
	}
	o = w - 1
l:
	g = 1
m:
	x = g + o
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	p = g + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if 9 < uint32((B-48)&255) {
		goto n
	}
	if uint32(g) < uint32(l1) {
		g = p
		goto m
	}
n:
	q = Fn9493(m, 1, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	y = p - 1
	if y != 0 {
		goto o
	}
p:
	F = Fn27938(m, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn9438(m, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return d * F
f:
	return -9999999
d:
	l = c - 1
	n = j
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if t == 45 {
		goto q
	}
	z = d
r:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	b = b + 1
	e = A
	d = z
	goto g
q:
	z = 0 - d
	goto r
k:
	return d * -9999999
i:
	o = b - 1
	goto l
a:
	return 0
o:
	base.MemoryCopy(m, q, o, y)
	goto p
}
func Fn418(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, y, b, i, j, z, e, A, B, k, l, C, c, f, D, n int32
	var o, E, F, p, q, r, s, t, u, v, G, H, w, I, J, K int32
	var L, N, g, O, P, Q, R, S, d, T, U, V, W, X, Y, Z int32
	var x, aa, ab, ac, ad, ae int32
	_, _, _ = R, U, X
	h = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-3) <= 4294967293 {
		goto h
	}
	e = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto i
	}
	k = 1
	l = Fn9542(m, e, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto c
	}
	p = e
	q = k
	r = 4
j:
	s = 9
	t = r
	u = p
	v = q
k:
	Fn9525(m, s, v, 0, t, u)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
l:
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	X = Fn9569(m, l1, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(Z-8))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	x = b + 12
	if x != 0 {
		goto m
	}
n:
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9652(m, ab, ac, 8893217, 2, d+588, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
d:
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	U = Fn9980(m, T, 8996731, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
e:
	if d != 0 {
		goto l
	}
	goto d
f:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = Fn14289(m, c+16, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	P = Fn13608(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn14230(m, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = P
	goto e
g:
	switch w {
	case 0:
		goto o
	default:
	case 2:
		goto f
	}
	Fn9533(m, 2, 9076839, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
p:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = H
	goto g
h:
	j = 1
	Fn9524(m, j, 2)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		s = j
		t = 0
		u = h
		v = h
		goto k
	}
a:
	return
c:
	if i == 1 {
		goto f
	}
	f = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 4 {
		goto q
	}
	o = 2
	E = Fn9548(m, f, b+8, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto p
	}
	p = f
	q = o
	r = 0
	goto j
i:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	c = B
	goto c
q:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	w = n
	goto g
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c + 16
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = Fn13393(m, 0, b+4, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = K
	goto e
m:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+584))
	*(*int32)(unsafe.Add(a, uint32(x))) = aa
	goto n
}
func Fn716(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, i, q, r, j, s, k, t, f, u, v, w, x, y int32
	var l, z, A, B, C, D, E, F, G, H, c, I, d, e, J, K int32
	var L, g, n, h, N, O, P, Q int32
	var R int64
	o = m.G0
	b = o - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 8675452
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b+40))) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 92
	q = Fn9560(m, p, 8703640, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	j = i - 72
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if s == 0 {
		goto d
	}
	f = i - 68
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	w = *(*int32)(unsafe.Add(a, uint32(b)+92))
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	R = int64(*(*int32)(unsafe.Add(a, uint32(b)+68)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	l = y & 2
	z = Fn20044(m, u, v, w, x, R, int32(uint32(l)>>1), b+60)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto e
	}
	c = Fn9458(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	if e == d {
		g = d
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if K == 0 {
		g = d
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	g = L
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	if l != 0 {
		goto f
	}
	n = 8990680
g:
	h = Fn9228(m, 9891572, c, 0, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	P = int32(*(*uint16)(unsafe.Add(a, uint32(h)+64)))
	Q = P | 16
	*(*uint16)(unsafe.Add(a, uint32(h)+64)) = uint16(Q)
b:
	m.G0 = b + 96
	return
a:
	return
d:
	k = 0
	Fn11869(m, k, 8915167, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
e:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = Fn20103(m, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = Fn19928(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	Fn692(m, j, C, 8577186, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	n = 8993328
	goto g
}
func Fn898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var V, b, W, X, Y, Z, v, aa, ab, ac, w, ad, k, l, x, y int32
	var z, e, ae, af, A, ag, ah, ai, aj, ak, d, al, am, n, an, o int32
	var ao, B, ap, aq, ar, C, as, p, q, D, E, F, f, at, au, av int32
	var aw, g, G, ax, ay, az, H, aA, r, s, I, J, K, h, aB, aC int32
	var L, aD, aE, aF, aG, N, O, aH, aI, aJ, aK, i, P, aL, aM, aN int32
	var Q, aO, t, u, R, S, T, j, aP, aQ, aR, aS, aT, aU, U, c int32
	_, _, _ = av, aF, aJ
	V = m.G0
	b = V - 32
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if W != 0 {
		c = 1
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if X != 0 {
		c = 2
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if Y == 1 {
		c = 3
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if Z != 0 {
		c = 4
		goto b
	}
	v = 1
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	if l2 == aa {
		e = v
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	w = ab + ac
	if w == 0 {
		e = v
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = ad
	l = w - 1
i:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	y = base.B2i32(x == 0)
	if x != 0 {
		e = y
		goto c
	}
	z = 1
	if l != 0 {
		k = k + z
		l = l - z
		goto i
	}
	e = y
c:
	if e != 0 {
		c = 5
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	af = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = 0
	ag = Fn876(m, l2, ae, af, A)
	a = m.M
	if ag == A {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ak + d
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = al + d
	am = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = am + d
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	an = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = an + d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = o
	ao = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ao + d
	B = 1
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	if l1 == ap {
		f = B
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = aq + ar
	if C == 0 {
		f = B
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = as
	q = C - 1
k:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	E = base.B2i32(D == 0)
	if D != 0 {
		f = E
		goto d
	}
	F = 1
	if q != 0 {
		p = p + F
		q = q - F
		goto k
	}
	f = E
d:
	if f == 0 {
		goto g
	}
l:
	Fn890(m, b+28)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn890(m, b+24)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn890(m, b+20)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn890(m, l3)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn890(m, b+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	U = aU
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = U
	c = 0
b:
	m.G0 = b + 32
	return c
j:
	Fn890(m, l3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn888(m, 1, l4)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		U = ai
		goto m
	}
a:
	return 0
g:
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	au = *(*int32)(unsafe.Add(a, _consts[5]))
	av = Fn882(m, at, au, b+24, b+16, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = 1
	ax = *(*int32)(unsafe.Add(a, _consts[3]))
	if g == ax {
		h = G
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	az = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = ay + az
	if H == 0 {
		h = G
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	r = aA
	s = H - 1
n:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	J = base.B2i32(I == 0)
	if I != 0 {
		h = J
		goto e
	}
	K = 1
	if s != 0 {
		r = r + K
		s = s - K
		goto n
	}
	h = J
e:
	if h == 0 {
		goto o
	}
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = Fn899(m, N, N, l4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn890(m, b+28)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	aJ = Fn883(m, O, l2, b+28, l4)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	P = 1
	aL = *(*int32)(unsafe.Add(a, _consts[3]))
	if i == aL {
		j = P
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = aM + aN
	if Q == 0 {
		j = P
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	t = aO
	u = Q - 1
p:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	S = base.B2i32(R == 0)
	if R != 0 {
		j = S
		goto f
	}
	T = 1
	if u != 0 {
		t = t + T
		u = u - T
		goto p
	}
	j = S
f:
	if j == 0 {
		goto g
	}
	goto l
o:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	L = Fn899(m, aB, aC, l4)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn890(m, b+12)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	aF = Fn883(m, L, l2, b+12, l4)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn1017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, p, b, q, h, r, c, d, s, j, t, e, f, u, k, v int32
	var l, w, x, y, z, n, A, B, C, g, D, E, F, o int32
	i = 0
	p = m.G0
	b = p - 96
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if q == i {
		goto c
	}
	h = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+504))
	*(*int32)(unsafe.Add(a, uint32(l0)+504)) = r + h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 504
	c = Fn27955(m, l1)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto d
	}
e:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	e = Fn27955(m, l2)
	a = m.M
	f = Fn9485(m, e&-8+24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	k = f + 16
	if e != 0 {
		goto f
	}
g:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(k+e))) = uint8(v)
	l = 4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	Fn1036(m, l0, l0+140, b, 5, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if x == 0 {
		g = h
		goto b
	}
	Fn981(m, l0, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if z == 4 {
		goto h
	}
	Fn11796(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn11871(m, 9020638, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = h
b:
	Fn11796(m, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn11796(m, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn11796(m, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = g
i:
	m.G0 = b + 96
	return o
c:
	o = i
	goto i
a:
	return 0
d:
	base.MemoryCopy(m, j, l1, c)
	goto e
f:
	base.MemoryCopy(m, k, l2, e)
	goto g
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(n) < 2 {
		g = n
		goto b
	}
	Fn11873(m, 9020638, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 1
	goto b
}
func Fn1382(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, A, ad, b, ae, af, B, C, l, D, ag, E, F, G, i, ah int32
	var H, n, o, I, ai, J, K, d, p, c, L, q, r, s, N, aj int32
	var O, e, ak, j, P, al, am, an, ao, ap, aq, ar, as, at, Q, R int32
	var S, au, av, T, f, t, u, v, U, aw, V, g, ax, w, x, y int32
	var z, W, ay, X, h, Y, az, aA, Z, aa, aB, aC, ab, aD, ac int32
	k = 0
	if l0 == k {
		b = k
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A == 0 {
		b = k
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	b = ad
g:
	if b == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch af - 1 {
	case 0:
		C = b
		goto h
	case 1:
		goto q
	default:
	}
d:
	return 0
p:
	Fn1201(m, 11, 1)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		return -1
	}
e:
	return 0
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if L == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if q == c {
		goto r
	}
	if q == 0 {
		goto s
	}
	if c == 0 {
		goto t
	}
	r = q
	s = c
u:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if N != aj {
		goto v
	}
	O = 1
	if N != 0 {
		r = r + O
		s = s + O
		goto u
	}
	e = 1
a:
	if e != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	j = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if j == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if P != 3 {
		goto j
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if al^28024|(am^108) != 0 {
		goto j
	}
	an = Fn27948(m, j, 8873668)
	a = m.M
	if an != 0 {
		goto f
	}
j:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ao != 2 {
		goto k
	}
	if P != 5 {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	if ap^1852599672|(aq^115) != 0 {
		goto l
	}
	ar = Fn27948(m, j, 9212347)
	a = m.M
	if ar != 0 {
		goto f
	}
l:
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	at = Fn27948(m, as, 8527451)
	a = m.M
	if at != 0 {
		goto k
	}
f:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Q != 0 {
		goto w
	}
x:
	S = 9908232
y:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	Fn1201(m, 14, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto e
	}
	return -1
z:
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if F == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if G == 0 {
		goto m
	}
	i = G
A:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ah == 1 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if H != 0 {
		i = H
		goto A
	}
m:
	n = 0
C:
	if n == 0 {
		goto D
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = o + 16
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if ai != 0 {
		goto E
	}
	J = 0
F:
	K = o
	d = I
	p = n
	c = J
	goto i
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = l + 16
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if ag != 0 {
		goto G
	}
	E = 0
H:
	K = l
	d = D
	p = C
	c = E
	goto i
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if B == 0 {
		goto z
	}
	C = B
	goto h
G:
	E = D
	goto H
B:
	n = i
	goto C
D:
	return 0
E:
	J = I
	goto F
r:
	e = 1
	goto a
s:
	e = 0
	goto a
t:
	e = 0
	goto a
v:
	e = 0
	goto a
k:
	T = *(*int32)(unsafe.Add(a, uint32(p)+48))
	if T != 0 {
		goto I
	}
	Z = j
J:
	aa = Fn12404(m, p, Z, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto e
	}
	if aa != 0 {
		ab = aa
		goto n
	}
	Fn1201(m, 14, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto e
	}
	return -1
w:
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if R != 0 {
		S = R
		goto y
	}
	goto x
n:
	if b == 0 {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = 1
	if uint32(ac) < uint32(aD-ac) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab
o:
	goto d
I:
	f = T
K:
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if c == t {
		goto L
	}
	if c == 0 {
		goto M
	}
	if t == 0 {
		goto N
	}
	u = c
	v = t
O:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if U != aw {
		goto P
	}
	V = 1
	if U != 0 {
		u = u + V
		v = v + V
		goto O
	}
	g = 1
b:
	if g != 0 {
		goto Q
	}
R:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if Y != 0 {
		f = Y
		goto K
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+8))
	Z = aA
	goto J
L:
	g = 1
	goto b
M:
	g = 0
	goto b
N:
	g = 0
	goto b
P:
	g = 0
	goto b
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+36))
	w = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if w == x {
		goto S
	}
	if w == 0 {
		goto T
	}
	if x == 0 {
		goto U
	}
	y = w
	z = x
V:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if W != ay {
		goto W
	}
	X = 1
	if W != 0 {
		y = y + X
		z = z + X
		goto V
	}
	h = 1
c:
	if h != 0 {
		ab = f
		goto n
	}
	goto R
S:
	h = 1
	goto c
T:
	h = 0
	goto c
U:
	h = 0
	goto c
W:
	h = 0
	goto c
}
func Fn1408(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, c, I, p, J, d, K, e, q, l, r, b, f, L, s, N int32
	var n, o, t, u, v, g, w, h, x, O, i, y, P, Q, R, S int32
	var z, A, B, T, U, V, C, D, W, X, Y, j, k, E, F, Z int32
	var aa, ab, G int32
	H = m.G0
	c = H - 32
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I != 1 {
		goto e
	}
	e = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q == 8 {
		goto f
	}
	z = q
g:
	if z&255 != 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = c + 32
	return
e:
	p = 1
	Fn9524(m, p, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		goto a
	}
b:
	return
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C-16)))
	if D == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	k = *(*int32)(unsafe.Add(a, uint32(y)))
	if j == k {
		goto k
	}
	if k != 0 {
		goto l
	}
	E = 0
m:
	if E == 0 {
		goto n
	}
	Z = Fn1409(m, j, k, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	if ab != 0 {
		goto a
	}
	if Z != 0 {
		goto o
	}
	G = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	goto a
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l2&1 != 0 {
		goto q
	}
	r = 25533608
r:
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if b == 0 {
		i = l
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if f == b {
		i = l
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if L&1 != 0 {
		goto s
	}
	v = f
t:
	g = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(g == b)
	if g == b {
		h = w
		goto c
	}
	if g != 0 {
		v = g
		goto t
	}
	h = w
c:
	x = h
u:
	if x == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	i = O
d:
	y = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if y != 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	Fn11869(m, 0, 9034556, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
v:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	z = S
	goto g
q:
	r = 25533656
	goto r
s:
	s = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if s == 0 {
		goto w
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+288))
	n = N
	o = s - 1
x:
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	u = base.B2i32(t == b)
	if t == b {
		h = u
		goto c
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto x
	}
	h = u
	goto c
w:
	x = 0
	goto u
h:
	if l2&1 != 0 {
		goto y
	}
	A = 25533608
z:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto A
	}
	U = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Fn9525(m, 4, 1, U+16, 0, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
y:
	A = 25533656
	goto z
A:
	Fn9525(m, 9, 1, 0, 19, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto a
j:
	W = *(*int32)(unsafe.Add(a, uint32(C)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = X
	Fn11869(m, 0, 9034556, c+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
l:
	E = j
	goto m
n:
	if j|k != 0 {
		goto B
	}
	F = 3
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	goto a
B:
	F = 2
	goto C
o:
	G = 3
	goto p
}
func Fn1823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, A, t, b, c, B, g, h, C, D, E, u, p, F, d, G int32
	var e, H, i, q, j, r, v, w, I, k, x, J, l, s, n, y int32
	var z, K, f, L, N int32
	o = 0
	A = m.G0
	t = 1024
	b = A - t
	m.G0 = b
	base.MemoryFill(m, b, o, t)
	c = -84
b:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
	g = 2
	h = 1
	*(*int32)(unsafe.Add(a, uint32(b+B<<(uint(g)%32)))) = h
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))))
	*(*int32)(unsafe.Add(a, uint32(b+C<<(uint(g)%32)))) = h
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))))
	*(*int32)(unsafe.Add(a, uint32(b+D<<(uint(g)%32)))) = h
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))))
	*(*int32)(unsafe.Add(a, uint32(b+E<<(uint(g)%32)))) = h
	u = c + 4
	if u != 0 {
		c = u
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(p)+12))
	d = Fn9485(m, F&-8+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	e = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if i == e {
		f = e
		goto a
	}
	q = d + 16
	if i != 1 {
		goto d
	}
	n = e
	y = o
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(p+16+y))))
	K = *(*int32)(unsafe.Add(a, uint32(b+z<<2)))
	if K == 0 {
		f = n
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(n+q))) = uint8(z)
	f = n + 1
a:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(f+d)+16)) = uint8(L)
	Fn11796(m, l0)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		m.G0 = b + 1024
		return 0
	}
c:
	return 0
d:
	j = e
	r = o
f:
	v = r + p
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+16))))
	I = *(*int32)(unsafe.Add(a, uint32(b+w<<2)))
	if I != 0 {
		goto g
	}
	k = j
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(v+17))))
	J = *(*int32)(unsafe.Add(a, uint32(b+x<<2)))
	if J != 0 {
		goto i
	}
	l = k
j:
	s = r + 2
	if i&-2 != s {
		j = l
		r = s
		goto f
	}
	if i&1 == 0 {
		f = l
		goto a
	}
	n = l
	y = s
	goto e
g:
	*(*uint8)(unsafe.Add(a, uint32(j+q))) = uint8(w)
	k = j + 1
	goto h
i:
	*(*uint8)(unsafe.Add(a, uint32(k+q))) = uint8(x)
	l = k + 1
	goto j
}
func Fn1855(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, p, G, d, H, e, c, I, J, f, K, q, L, i int32
	var j, r, s, t, g, u, h, v, N, k, O, P, Q, w, x, y int32
	var R, z, S, l, n, T, A, U, V, B, W, X, C, Y, Z, o int32
	var aa, ab, ac, D, ad int32
	E = m.G0
	b = E - 16
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != 3 {
		goto f
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 8 {
		goto g
	}
	k = c
h:
	if k == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn9525(m, 3, 1, P+16, 0, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
f:
	p = 3
	Fn9524(m, p, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto b
	}
a:
	return
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if w == 3 {
		l = 1
		goto e
	}
	if w != 2 {
		goto j
	}
	l = 0
e:
	n = l0 + 80
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if T == 4 {
		goto k
	}
	U = Fn9548(m, n, b+12, 3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = X
m:
	if C <= 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(Z-8)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[12]))) = 1
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13]))) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ab = Fn2091(m, o, l, aa, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto o
	}
	D = 0
	Fn8924(m, D, 2, 8786329, D)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	if c == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if f == c {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if K&1 != 0 {
		goto p
	}
	t = f
q:
	g = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(g == c)
	if g == c {
		h = u
		goto d
	}
	if g != 0 {
		t = g
		goto q
	}
	h = u
d:
	v = h
r:
	if v != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[11]))
	k = N
	goto h
p:
	q = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if q == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+288))
	i = L
	j = q - 1
t:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	s = base.B2i32(r == c)
	if r == c {
		h = s
		goto d
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto t
	}
	h = s
	goto d
s:
	v = 0
	goto r
i:
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
j:
	x = l0 - -64
	y = Fn9545(m, x, 2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if y != 2 {
		l = base.B2i32(y != 0)
		goto e
	}
	z = 2
	Fn9525(m, 9, z, 0, z, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
k:
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	C = A
	goto m
l:
	B = 0
	Fn9525(m, 9, 3, B, B, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9533(m, 3, 8957879, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
}
func Fn2572(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, A, b, B, l, n, o, C, p, d, q, r, s, D, E, t int32
	var u, v, w, F, G, e, H, I, J, h, K, L, x, f, i, N int32
	var O, y, z, P, c, j, Q, R, g, S, T int32
	k = 0
	A = m.G0
	b = A - 16
	m.G0 = b
	Fn2371(m, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(n) {
		goto g
	}
	if n == 0 {
		goto c
	}
	d = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q != 6 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	h = r
i:
	if h == 0 {
		goto j
	}
	L = m.G0
	x = 16
	f = L - x
	m.G0 = f
	i = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	N = Fn24708(m, i, h+x, i, f+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.G0 = f + 16
	g = N
d:
	if g != 0 {
		goto k
	}
	Fn2376(m, 1, 8660139)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
e:
	P = m.G0
	c = P - 16
	m.G0 = c
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	Q = Fn24708(m, j, j, c+12, c+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.G0 = c + 16
	g = Q
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	z = y
	goto e
m:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = J
	goto i
c:
	G = m.G0
	e = G - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	H = Fn24710(m, e+12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.G0 = e + 16
	g = H
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto c
f:
	Fn9525(m, t, v, 0, w, u)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
g:
	o = 1
	Fn9524(m, 0, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = 0
	t = o
	u = p
	v = k
	w = p
	goto f
o:
	s = 1
	D = Fn9555(m, d, b+12, b+8, s)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto m
	}
	t = 9
	u = d
	v = s
	w = 29
	goto f
h:
	switch q - 1 {
	case 0:
		goto n
	default:
		goto o
	case 3:
		goto l
	}
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = K
	goto e
k:
	Fn2425(m, g, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2816(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, D, b, r, E, d, F, e, c, G, k, f, H, s, I, l int32
	var n, t, u, v, g, w, h, x, J, o, i, y, K, L, p, N int32
	var O, P, Q, R, z, A, B, C, S, T, U, V, j, W, X, Y int32
	var Z int32
	_ = Y
	q = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r&-2 != 2 {
		goto g
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[14]))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 8 {
		goto h
	}
	p = c
i:
	if p != 0 {
		goto j
	}
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
g:
	Fn9524(m, 2, 3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	return
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = Fn2815(m, o, W, X, l1, j, 2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
k:
	j = 0
	goto c
j:
	U = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn9525(m, 3, 1, U+16, 0, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
d:
	z = 1
	if r == 2 {
		j = z
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if A == 3 {
		j = z
		goto c
	}
	if A == 2 {
		goto k
	}
	B = l0 + 80
	C = Fn9545(m, B, 3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if C == 2 {
		goto l
	}
	j = base.B2i32(C != 0)
	goto c
m:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	goto d
n:
	O = Fn9555(m, i, b+12, b+8, 2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto d
	}
	Fn9525(m, 9, 2, 0, 28, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
h:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		o = k
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if f == c {
		o = k
		goto f
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if H&1 != 0 {
		goto o
	}
	v = f
p:
	g = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(g == c)
	if g == c {
		h = w
		goto e
	}
	if g != 0 {
		v = g
		goto p
	}
	h = w
e:
	x = h
q:
	if x == 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	o = J
f:
	i = l0 - -64
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if y == 6 {
		goto m
	}
	if y != 4 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	goto d
r:
	L = *(*int32)(unsafe.Add(a, _consts[14]))
	p = L
	goto i
o:
	s = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if s == 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+288))
	l = I
	n = s - 1
t:
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	u = base.B2i32(t == c)
	if t == c {
		h = u
		goto e
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto t
	}
	h = u
	goto e
s:
	x = 0
	goto q
l:
	Fn9525(m, 9, 3, 0, 2, B)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, p, c, q, r, f, g, d, s, e int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, h int32
	if l1 == l2 {
		goto b
	}
	b = l1
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch i {
	case 0:
		goto d
	default:
	case 9, 10, 12, 13, 32:
		goto e
	case 47, 62:
		goto f
	case 61:
		goto g
	}
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if x&16 == 0 {
		goto i
	}
j:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	B = Fn3352(m, z, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2582
	D = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	F = *(*int32)(unsafe.Add(a, uint32(E)+28))
	*(*int32)(unsafe.Add(a, uint32(F))) = b
	return b
b:
	return l1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
m:
	return l2
e:
	h = b + 1
	if h != l2 {
		b = h
		goto c
	}
	goto m
d:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if w != 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2583
	return b
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2583
	return b
g:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if j&16 == 0 {
		goto n
	}
o:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = Fn3352(m, l, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto p
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = *(*int32)(unsafe.Add(a, uint32(q)+28))
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(f) < uint32(c+1) {
		goto q
	}
	e = c
r:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, u, b, 44)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2582
	return b + 1
n:
	Fn3365(m, l0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto o
	}
a:
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
q:
	g = f - c + 4097
	d = Fn3530(m, c, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d
	if d == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d + g
	e = d
	goto r
i:
	Fn3365(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
}
func Fn3565(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, v, j, c, f, k, w, l, n, x, y, o, z, A, B int32
	var C, p, D, E, g, h, d, i, q, F, r, s, G, H, t, I int32
	var J, K, L, u, N int32
	var O, P, Q, R int64
	_, _ = A, J
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e == 0 {
		g = b
		goto b
	}
	if b == 0 {
		goto d
	}
	if 2 < uint32(e) {
		g = b
		goto b
	}
	if uint32(b) <= 2 {
		goto e
	}
	Fn2992(m, l1+4, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = E
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch h {
	case 0, 5:
		goto c
	default:
	}
	if uint32(h) <= 2 {
		goto f
	}
	if h == 4 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
c:
	return 0
d:
	if uint32(e) <= 2 {
		goto h
	}
i:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	return j
h:
	Fn2992(m, l1+4, l2)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto i
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	c = l1 + 4
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto k
	}
	o = f
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = Fn2991(m, c, l2, o, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C != 0 {
		goto m
	}
	p = 2
n:
	return p
j:
	O = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(c))) = O
	return 0
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l) <= uint32(w) {
		goto o
	}
	Fn2992(m, c, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = y
	goto l
o:
	n = l + 1
	if n != 0 {
		goto p
	}
q:
	return 0
p:
	base.MemoryCopy(m, k, f, n)
	goto q
m:
	p = 0
	goto n
f:
	d = l1 + 4
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 0 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q != 0 {
		goto s
	}
	t = i
t:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = Fn2991(m, d, l2, t, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if L != 0 {
		goto u
	}
	u = 2
v:
	return u
r:
	P = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(d))) = P
	return 0
s:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(r) <= uint32(F) {
		goto w
	}
	Fn2992(m, d, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = H
	goto t
w:
	s = r + 1
	if s == 0 {
		goto c
	}
	base.MemoryCopy(m, q, i, s)
	return 0
u:
	u = 0
	goto v
g:
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = R
	return 0
}
func Fn3935(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, aq, ar, N, as, at, O, au, av, P, aw, ax, Q, ay, az, aA int32
	var aB, R, S, T, q, aC, U, V, r, b, s, c, t, aD, aE, u int32
	var W, X, Y, h, i, aF, aG, aH, Z, v, w, x, j, aI, aa, ab int32
	var y, d, z, e, A, aJ, aK, B, ac, ad, ae, k, l, aL, aM, aN int32
	var af, ag, C, D, E, ah, n, F, aO, ai, aj, G, f, H, g, I int32
	var aP, aQ, J, ak, al, am, o, p, aR, aS, aT, an, ao, ap, K int32
	L = l1 - 2
	if 21 < uint32(L) {
		goto a
	}
	switch L {
	case 0:
		Q = l1
		goto j
	case 1, 2:
		P = l1
		goto k
	case 3:
		O = l1
		goto l
	case 4:
		N = l1
		goto m
	default:
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[15]))))
	N = l1 + ar
m:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[15]))))
	O = N + at
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[15]))))
	P = O + av
k:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[15]))))
	Q = P + ax
j:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1-1))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[15]))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[15]))))
	R = az + (Q + aB)
	if 108 < uint32(R) {
		goto a
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(R)+uint32(_consts[16]))))
	if S < 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(S<<2)+uint32(_consts[17])))
	q = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aC = Fn27955(m, q)
	a = m.M
	if aC != l1 {
		goto a
	}
	if l1 == 0 {
		goto n
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if U != 0 {
		goto o
	}
	Y = l0
p:
	h = Y
	i = 0
b:
	aF = Fn27806(m, i)
	a = m.M
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aH = Fn27806(m, aG)
	a = m.M
	Z = aF - aH
q:
	if Z == 0 {
		K = T
		goto f
	}
a:
	v = *(*int32)(unsafe.Add(a, _consts[17]))
	if v != 0 {
		goto r
	}
s:
	K = 0
f:
	return K
n:
	Z = 0
	goto q
o:
	V = 1
	r = q + V
	b = l0
	s = l1 - V
	c = U
t:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if t == 0 {
		h = b
		i = c
		goto b
	}
	if s == 0 {
		h = b
		i = c
		goto b
	}
	if c != t {
		goto u
	}
v:
	u = 1
	W = b + u
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if X != 0 {
		r = r + u
		b = W
		s = s - u
		c = X
		goto t
	}
	Y = W
	goto p
u:
	aD = Fn27806(m, c)
	a = m.M
	aE = Fn27806(m, t)
	a = m.M
	if aD != aE {
		h = b
		i = c
		goto b
	}
	goto v
r:
	w = v
	x = 25486388
w:
	j = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if j == 0 {
		goto g
	}
	aI = Fn27955(m, j)
	a = m.M
	if aI != l1 {
		goto g
	}
	if l1 == 0 {
		goto x
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aa != 0 {
		goto y
	}
	ae = l0
z:
	k = ae
	l = 0
c:
	aL = Fn27806(m, l)
	a = m.M
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aN = Fn27806(m, aM)
	a = m.M
	af = aL - aN
A:
	if af == 0 {
		K = w
		goto f
	}
g:
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if ag != 0 {
		w = ag
		x = x + 4
		goto w
	}
	C = 25486384
	D = v
B:
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if E == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	if ah == 0 {
		goto d
	}
	n = ah
	F = E + 4
C:
	aO = Fn27955(m, n)
	a = m.M
	if aO != l1 {
		goto h
	}
	if l1 == 0 {
		goto D
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ai != 0 {
		goto E
	}
	am = n
F:
	o = am
	p = 0
e:
	aR = Fn27806(m, p)
	a = m.M
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aT = Fn27806(m, aS)
	a = m.M
	an = aR - aT
G:
	if an != 0 {
		goto h
	}
	return D
x:
	af = 0
	goto A
y:
	ab = 1
	y = j + ab
	d = l0
	z = l1 - ab
	e = aa
H:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if A == 0 {
		k = d
		l = e
		goto c
	}
	if z == 0 {
		k = d
		l = e
		goto c
	}
	if e != A {
		goto I
	}
J:
	B = 1
	ac = d + B
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ad != 0 {
		y = y + B
		d = ac
		z = z - B
		e = ad
		goto H
	}
	ae = ac
	goto z
I:
	aJ = Fn27806(m, e)
	a = m.M
	aK = Fn27806(m, A)
	a = m.M
	if aJ != aK {
		k = d
		l = e
		goto c
	}
	goto J
d:
	ap = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if ap != 0 {
		C = C + 4
		D = ap
		goto B
	}
	goto s
h:
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	if ao != 0 {
		n = ao
		F = F + 4
		goto C
	}
	goto d
D:
	an = 0
	goto G
E:
	aj = 1
	G = l0 + aj
	f = n
	H = l1 - aj
	g = ai
K:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if I == 0 {
		o = f
		p = g
		goto e
	}
	if H == 0 {
		o = f
		p = g
		goto e
	}
	if g != I {
		goto L
	}
i:
	J = 1
	ak = f + J
	al = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if al != 0 {
		G = G + J
		f = ak
		H = H - J
		g = al
		goto K
	}
	am = ak
	goto F
L:
	aP = Fn27806(m, g)
	a = m.M
	aQ = Fn27806(m, I)
	a = m.M
	if aP != aQ {
		o = f
		p = g
		goto e
	}
	goto i
	goto i
}
func Fn4005(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, f, s, t, u, d, e, v, w, x, y, z int32
	var A, B, c, g, C, D, E, h, i, F, G, H, I, J, K, L int32
	var j, N, O, P, Q, R, k, S, T, U, V, W, l, X, Y, Z int32
	var aa, ab, n, ac, ad, ae, af, ag int32
	o = m.G0
	b = o - 80
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	r = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 68
	if q == 8 {
		goto d
	}
	f = 0
e:
	s = Fn9561(m, p, f, 8556645, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(y) <= 1 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	F = Fn27955(m, i)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(h)+856))
	H = *(*int32)(unsafe.Add(a, uint32(G)+56))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, h, i, F)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 80
	return
d:
	f = l0 + 16
	goto e
a:
	return
f:
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	Fn11869(m, 0, 8914978, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	Fn11869(m, 0, 8893983, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if K&1 == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(j)+856))
	O = *(*int32)(unsafe.Add(a, uint32(N)+68))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(k)+856))
	T = *(*int32)(unsafe.Add(a, uint32(S)+76))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(l)+856))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+68))
	Z = m.T0[Y].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+856))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	ae = m.T0[ad].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn4094(m, U, Z, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4056(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, o, p, q, g, r, s, t, e, f, u, v, w, x, y int32
	var z, A, B, h, C, D, E, F, d, i, G, H, I, j, k, J int32
	var l, K, n, L, N, O, P, Q, R int32
	c = m.G0
	b = c + -64
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if p == 8 {
		goto c
	}
	g = 0
d:
	r = Fn9561(m, o, g, 9067766, c+-16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(x) <= 1 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	if h == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, uint32(F)+48))
	if d == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn9571(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if k != 0 {
		goto i
	}
	l = 9355702
j:
	Fn9598(m, l1, 8479954, 7, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if j != 0 {
		goto k
	}
	n = 9355702
l:
	Fn9598(m, l1, 8661969, 9, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn9598(m, l1, 8594286, 3, 9355702)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn9595(m, l1, 8735188, 10, I)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn9595(m, l1, 8735016, 10, H)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn9595(m, l1, 8617866, 6, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn9595(m, l1, 8789145, 5, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
c:
	g = l0 + 16
	goto d
a:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	Fn11869(m, 0, 8914978, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	Fn11869(m, 0, 8893983, c+-48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	Fn11869(m, 0, 8893983, c+-32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	i = 0
	Fn8924(m, i, 2, 8908153, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
i:
	l = k
	goto j
k:
	n = j
	goto l
}
func Fn4343(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, x, d, i, j, y, k, z, b, g, l, n, o, A, p, q int32
	var r, s, B, C, e, D, E, F, G, H, I, J, K, t, c, L int32
	var u, N, O, P, Q, v, R, h, S, T, U, V, w int32
	f = 0
	x = m.G0
	d = x - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(i) {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(z-8)))
	if i == 0 {
		e = f
		goto b
	}
	g = l0 + 48
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if l == 6 {
		goto f
	}
	n = 1
	if l == n {
		e = f
		goto b
	}
	o = Fn9542(m, g, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if o != 0 {
		e = o
		goto b
	}
	p = 9
	q = g
	r = n
	s = 5
g:
	Fn9525(m, p, r, 0, s, q)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	return
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		goto h
	}
	I = int32(*(*uint16)(unsafe.Add(a, _consts[20])))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(I)
	J = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K != 0 {
		goto i
	}
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	if v == 0 {
		goto k
	}
	h = m.T0[v].(func(*base.Module, int32, int32) int32)(m, b, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if h == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if V&64 != 0 {
		goto m
	}
	w = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	goto c
f:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	e = C
	goto b
e:
	j = 1
	Fn9524(m, 0, j)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		k = 0
		p = j
		q = k
		r = f
		s = k
		goto g
	}
a:
	return
h:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 16
	Fn11869(m, 0, 8893807, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
i:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	u = L - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u == t {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if O&-1008 != 0 {
		goto d
	}
	Fn11207(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto j
o:
	Fn11591(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
k:
	Fn4326(m, b, 0, 9204058, 9255475)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
l:
	T = Fn27948(m, b+32, 9209722)
	a = m.M
	if T != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
p:
	Fn4327(m, b, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto q
m:
	w = 6
	goto n
}
func Fn4355(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, g, q, r, s, t, u, h, i, v, w, c, x, y int32
	var d, z, A, e, B, C, f, D, E, F, G, j, H, k, I, J int32
	var l, K, n, L, N, O, P int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if o != 0 {
		goto j
	}
k:
	if l1 != 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if t&1 == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	h = u - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h
	if h != 0 {
		goto l
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto m
	}
n:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if x&1 != 0 {
		goto o
	}
	Fn9438(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if z&1 != 0 {
		goto p
	}
	Fn9438(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto e
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if B&1 != 0 {
		goto q
	}
	Fn9438(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
		goto f
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if D&1 != 0 {
		goto r
	}
	Fn9438(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if F != 0 {
		goto s
	}
t:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if j == 0 {
		goto g
	}
	Fn11312(m, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if I&1 != 0 {
		goto u
	}
	Fn9438(m, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l == 0 {
		goto h
	}
	Fn11312(m, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if L&1 == 0 {
		goto v
	}
	Fn27978(m, n)
	a = m.M
h:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if O&1 != 0 {
		goto w
	}
	Fn9438(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
l:
	return
j:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	g = p - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g == 0 {
		goto x
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r&-1008 != 0 {
		goto i
	}
	Fn11207(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	goto k
x:
	Fn11591(m, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto i
	}
a:
	return
m:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	m.T0[v].(func(*base.Module, int32))(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto n
o:
	Fn27978(m, c)
	a = m.M
	goto c
p:
	Fn27978(m, d)
	a = m.M
	goto d
q:
	Fn27978(m, e)
	a = m.M
	goto e
r:
	Fn27978(m, f)
	a = m.M
	goto f
s:
	Fn11796(m, l0+72)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto t
u:
	Fn27978(m, k)
	a = m.M
	goto g
v:
	Fn9438(m, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto h
w:
	Fn27978(m, l0)
	a = m.M
	return
}
func Fn4381(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, u, b, i, v, j, w, e, x, y, k, z, A, l, n, o int32
	var p, B, c, f, q, C, D, E, d, r, F, G, H, s, I, g int32
	var J, K, L, N, O, P, Q, R, S, T, U, t, V, W int32
	h = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	i = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != i {
		goto d
	}
	e = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 4 {
		goto e
	}
	k = 1
	z = Fn9548(m, e, b+12, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto c
	}
	l = e
	n = k
	o = 9
f:
	p = 0
	Fn9525(m, o, n, p, p, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = c - 24
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if q == 0 {
		goto g
	}
	d = c - 88
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if F == 0 {
		goto h
	}
	g = c - 80
	J = int32(*(*uint16)(unsafe.Add(a, _consts[20])))
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(J)
	K = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(r)+28))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, d, L, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	switch O + 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
d:
	j = 1
	Fn9524(m, j, j)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		l = h
		n = h
		o = i
		goto f
	}
a:
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	goto c
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 16
	Fn11869(m, 0, 8893807, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if G == 20 {
		goto k
	}
	Fn4326(m, q, d, 9204058, 8542380)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c-74))))
	if H&12 != 0 {
		goto l
	}
	s = 3
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	goto b
l:
	s = 2
	goto m
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if T == 20 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn4326(m, V, d, 9204058, 8785393)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	Q = Fn27948(m, g, 9209722)
	a = m.M
	if Q != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn4327(m, R, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto p
n:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c-74))))
	if U&12 != 0 {
		goto q
	}
	t = 3
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	goto b
q:
	t = 2
	goto r
}
func Fn4454(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, c, r, s, t, i, b, u, v, w, x, y, z, A, j, d int32
	var B, k, C, D, E, F, l, n, G, o, H, g, I, h, J, K int32
	var L, e, f, N, p, O int32
	q = m.G0
	c = q - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	s = Fn9560(m, r, 9051863, c+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(i-8)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto d
	}
	y = int32(*(*uint16)(unsafe.Add(a, _consts[20])))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(y)
	z = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A != 0 {
		goto e
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = *(*int32)(unsafe.Add(a, uint32(F)))
	if l == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	H = *(*int32)(unsafe.Add(a, uint32(o)+12))
	g = Fn27131(m, l, o+16, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if g == 0 {
		goto h
	}
	e = Fn27955(m, g)
	a = m.M
	f = Fn9485(m, e&-8+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	p = f + 16
	if e != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(e+p))) = uint8(O)
	Fn27978(m, g)
	a = m.M
b:
	m.G0 = c + 32
	return
a:
	return
d:
	v = *(*int32)(unsafe.Add(a, uint32(i)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 16
	Fn11869(m, 0, 8893807, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
e:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	k = B - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k == j {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if D&-1008 != 0 {
		goto c
	}
	Fn11207(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto f
k:
	Fn11591(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
g:
	n = 0
	Fn11869(m, n, 8915501, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
h:
	h = 0
	Fn4465(m, b, h, 7, h, h, 8981067, 83)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn27948(m, b+32, 9209722)
	a = m.M
	if K == 0 {
		goto b
	}
	Fn4327(m, b, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
i:
	base.MemoryCopy(m, p, g, e)
	goto j
}
func Fn4603(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, l, G, d, H, e, c, I, J, f, K, s, L, n, o int32
	var t, u, v, g, w, h, x, N, p, O, y, q, z, P, A, B int32
	var Q, R, S, T, U, i, C, r, V, D, W, X, E, Y, Z, j int32
	var k, aa, ab, ac int32
	F = m.G0
	b = F - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-4) <= 4294967292 {
		goto g
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[22]))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 8 {
		goto h
	}
	p = c
i:
	if p != 0 {
		goto j
	}
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
g:
	Fn9524(m, 1, 3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto b
	}
a:
	return
c:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ab = Fn4601(m, l1, e, aa, k, j)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	C = 3
	if l != C {
		j = C
		k = i
		goto c
	}
	r = l0 + 80
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if V == 4 {
		goto k
	}
	W = Fn9548(m, r, b+8, 3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = Z
	k = i
	goto c
j:
	T = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn9525(m, 3, 1, T+16, 0, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
d:
	y = 1
	if l == y {
		goto m
	}
	q = l0 - -64
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if z != 4 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	A = P
	B = 0
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	i = B
	goto f
h:
	if c == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if f == c {
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if K&1 != 0 {
		goto p
	}
	v = f
q:
	g = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(g == c)
	if g == c {
		h = w
		goto e
	}
	if g != 0 {
		v = g
		goto q
	}
	h = w
e:
	x = h
r:
	if x != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[22]))
	p = N
	goto i
p:
	s = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if s == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+288))
	n = L
	o = s - 1
t:
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	u = base.B2i32(t == c)
	if t == c {
		h = u
		goto e
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto t
	}
	h = u
	goto e
s:
	x = 0
	goto r
m:
	j = 3
	k = y
	goto c
u:
	Q = Fn9548(m, q, b+12, 2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		i = 0
		goto f
	}
	Fn9525(m, 9, 2, 0, 1, q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
n:
	if z != 1 {
		goto u
	}
	A = 0
	B = 1
	goto o
k:
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	j = D
	k = i
	goto c
l:
	E = 0
	Fn9525(m, 9, 3, E, E, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4750(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, G, H, I, p, J, K, e, i, L, q, N, O, r, P int32
	var Q, s, R, S, T, U, t, V, W, X, Y, u, v, c, w, Z int32
	var aa, j, k, ab, x, l, y, f, g, ac, z, ad, ae, A, n, B int32
	var o, h, C, D, af, ag, ah, ai, aj, E, ak, al, am, an, ao, F int32
	var ap, aq, ar, as, at int32
	_, _, _, _, _, _, _ = N, R, X, Z, ah, an, aq
	d = m.G0
	b = d + -64
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d + -4
	H = Fn9560(m, G, 9066092, d+-16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int32)(unsafe.Add(a, uint32(p)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	e = p - K
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto h
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(i)+228)))
	P = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if P != 1 {
		goto d
	}
	if r&128 != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[24]))
	s = 0
	R = Fn10001(m, Q, s, 8402212, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
h:
	L = *(*int32)(unsafe.Add(a, _consts[25]))
	q = 0
	N = Fn10001(m, L, q, 8490495, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
d:
	if r&256 == 0 {
		u = i
		goto e
	}
	T = Fn4880(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if T != -1 {
		u = t
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int32)(unsafe.Add(a, _consts[26]))
	X = Fn10001(m, W, 0, 8787063, d+-32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
e:
	v = u + 36
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w == 0 {
		goto i
	}
	j = w
j:
	k = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = *(*int32)(unsafe.Add(a, uint32(k+(ab|j)<<2)))
	if x == -1 {
		goto k
	}
	l = x + k
	y = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if y == c {
		o = l
		goto f
	}
	f = l
	g = y
l:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ac != j {
		goto c
	}
	if g == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z != ad {
		goto c
	}
	ae = Fn27942(m, g+16, c+16, z)
	a = m.M
	if ae == 0 {
		o = f
		goto f
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if A == -1 {
		goto m
	}
	n = A + k
	B = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if B != c {
		f = n
		g = B
		goto l
	}
	o = n
f:
	h = o
g:
	if h != 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, _consts[25]))
	ah = Fn10001(m, ag, 0, 8904890, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
o:
	aj = D | 6
	*(*uint16)(unsafe.Add(a, uint32(C)+106)) = uint16(aj)
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(E)+228)))
	al = ak | 2
	*(*uint16)(unsafe.Add(a, uint32(E)+228)) = uint16(al)
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = Fn4818(m, am, d+-8)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
i:
	Z = Fn11765(m, c)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = aa
	goto j
k:
	h = 0
	goto g
m:
	h = 0
	goto g
n:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+106)))
	if D&4 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	ap = *(*int32)(unsafe.Add(a, _consts[26]))
	aq = Fn10001(m, ap, 0, 8580213, d+-48)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9438(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4871(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, A, l, n, f, B, C, e, D, E, o, F, h, G, p int32
	var H, q, I, i, J, K, L, r, s, c, t, N, O, P, u, v int32
	var Q, R, S, T, w, g, U, V, W, X, Y, Z, aa, ab, x, j int32
	var ac, y, z, ad, d int32
	b = l0
	k = l1
f:
	if k&1 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if A == 0 {
		goto b
	}
	l = b
	n = b
g:
	f = Fn4870(m, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if C == 0 {
		h = f
		goto d
	}
	e = Fn4870(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if E == 0 {
		h = e
		goto d
	}
	o = Fn4870(m, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if o != e {
		l = e
		n = o
		goto g
	}
b:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+107)))
	if G&1 == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, _consts[27]))
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	I = *(*int32)(unsafe.Add(a, uint32(q)+224))
	i = H + I*12
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)))
	switch L {
	case 0:
		s = i
		c = q
		goto e
	case 1:
		goto i
	default:
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	x = ab
j:
	j = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 2 {
		d = j
		goto c
	}
	if j != 0 {
		d = j
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	y = 0
	z = Fn9264(m, ac, 8990680, 16, y, y)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	d = z
c:
	return d
k:
	if h != b {
		b = h
		k = 1
		goto f
	}
	goto b
a:
	return 0
d:
	goto k
i:
	aa = *(*int32)(unsafe.Add(a, uint32(i+4)))
	return aa
l:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+184)))
	return Z
e:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		d = t
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+229)))
	if N&1 != 0 {
		goto m
	}
	u = c + 180
n:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		d = v
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = Fn8907(m, Q+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		d = 0
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	w = 0
	g = Fn9264(m, T+16, 8990680, 18, w, w)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+229)))
	if V&1 == 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, _consts[27]))
	X = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(W+X*12))) = g
	return g
p:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	s = r + 180
	c = r
	goto e
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	switch p {
	case 0:
		goto p
	case 1:
		goto l
	default:
		x = p
		goto j
	}
m:
	O = *(*int32)(unsafe.Add(a, _consts[27]))
	P = *(*int32)(unsafe.Add(a, uint32(c)+224))
	u = O + P*12
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = g
	return g
}
func Fn5408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, r, i, s, t, u, g, j, v, w, x, y, z, A, B int32
	var k, C, D, l, e, n, E, F, f, G, H, d, I, J, o, K int32
	var p, L, q, N, O, h int32
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+-48))) = c + -36
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -32
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + -24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c + -28
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -20
	i = -1
	s = Fn9560(m, r, 8999500, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		h = i
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	j = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if j <= 0 {
		h = i
		goto c
	}
	Fn5440(m, c+-16, j+2, 9086467, 4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn5480(m, c+-16, w, x, l1, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	A = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn5441(m, c+-16, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if k != 0 {
		goto e
	}
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l2))) = N
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l3))) = O
	h = 0
c:
	m.G0 = b - -64
	return h
a:
	return 0
e:
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	D = *(*int32)(unsafe.Add(a, uint32(g)+16))
	l = k
	e = D
g:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if n != 6 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if G&64 != 0 {
		d = f
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
	d = f
d:
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn5441(m, c+-16, d+16, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o&64 != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	p = K - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	if o&128 != 0 {
		goto i
	}
	Fn9438(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	q = l - 1
	if q != 0 {
		l = q
		e = e + (C<<1&8 ^ 24)
		goto g
	}
	goto f
h:
	if n == 0 {
		goto b
	}
	E = Fn11646(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = E
	goto d
i:
	Fn27978(m, d)
	a = m.M
	goto b
}
func Fn5458(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, G, b, H, I, e, p, f, g, q, J, r, K, h, L, s int32
	var N, O, j, i, k, t, u, v, P, w, x, y, z, A, l, B int32
	var C, D, E, Q, F, n, o, R, S, T, U, V, W, X, Y, c int32
	_ = X
	d = 0
	G = m.G0
	b = G - 4112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	H = Fn5444(m, l0, b+16, 4095, b+12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H < 0 {
		c = d
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		c = d
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch p - 36 {
	case 0:
		goto h
	default:
	case 6:
		goto i
	case 7, 22:
		goto d
	case 9:
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = base.I32_extend8_s(p)
	W = *(*int32)(unsafe.Add(a, _consts[28]))
	X = Fn10001(m, W, 0, 9318707, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = d
b:
	m.G0 = b + 4112
	return c
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	U = Fn9495(m, b+16, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = U
	goto b
d:
	if uint32(e) < 2 {
		goto k
	}
	goto e
i:
	if uint32(e) < 3 {
		goto d
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(b)+17)))
	if T != 12589 {
		goto e
	}
	c = d
	goto b
h:
	j = b + 16 | 1
f:
	i = j + 1
	k = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	t = k & 255
	if t == 32 {
		j = i
		goto f
	}
	if 4294967290 < uint32(k-14) {
		j = i
		goto f
	}
	u = 1
	switch t - 43 {
	case 0:
		v = u
		goto g
	default:
	case 2:
		goto l
	}
	w = i - 1
	x = k
	y = u
m:
	z = 0
	A = x - 48
	if uint32(A) <= 9 {
		goto n
	}
	n = z
o:
	if y != 0 {
		goto p
	}
	o = n
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	R = Fn5452(m, l0, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = R
	goto b
j:
	f = e - 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if g != 0 {
		goto r
	}
s:
	if 0 < f {
		goto t
	}
u:
	Fn5469(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = d
	goto b
r:
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if q&64 != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	r = J - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	if r != 0 {
		goto c
	}
	if q&128 != 0 {
		goto v
	}
	Fn9438(m, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	goto s
v:
	Fn27978(m, g)
	a = m.M
	goto c
t:
	h = Fn9485(m, f&2147483640+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	s = h + 16
	if f != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = h
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(f+s))) = uint8(N)
	goto u
w:
	base.MemoryCopy(m, s, b+16|1, f)
	goto x
g:
	P = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	w = i
	x = P
	y = v
	goto m
l:
	v = 0
	goto g
n:
	l = w + 1
	B = A
	C = z
y:
	D = 10
	E = C*D - B
	Q = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	F = Q - 48
	if uint32(F) < uint32(D) {
		l = l + 1
		B = F
		C = E
		goto y
	}
	n = E
	goto o
p:
	o = 0 - n
	goto q
}
func Fn5538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, c, b, l, g, r, s, h, t, u, n, d, v, w, x, o int32
	var i, e, y, z, j, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, p, T, U, V, q, W, f int32
	var X float64
	_ = U
	k = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	if k < l2 {
		goto e
	}
f:
	f = 0
c:
	m.G0 = b - -64
	return f
d:
	Fn9438(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = g
	goto c
e:
	l = k
g:
	g = -1
	r = Fn5456(m, l0, c+-52)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r < 0 {
		f = g
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h&1 != 0 {
		f = g
		goto c
	}
	t = Fn11253(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	if 0 < h {
		goto h
	}
i:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = Fn11300(m, T, c+-48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = l + 1
	if q != l2 {
		l = q
		goto g
	}
	goto f
a:
	return 0
h:
	n = 0
j:
	d = Fn5458(m, l0, c+-8)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		f = g
		goto c
	}
	w = Fn5451(m, l0, c+-4, c+-28)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w < 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o != 58 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	O = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9572(m, c+-48, d, N, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	Fn9438(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	p = n + 2
	if p < h {
		n = p
		goto j
	}
	goto i
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9573(m, c+-48, d, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
k:
	if o != 36 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+36))
	e = Fn5452(m, l0, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	z = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 57 < z {
		goto m
	}
	j = 0
	A = Fn11629(m, e, i, c+-12, c+-24, j, j, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	switch A - 4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
m:
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9578(m, c+-48, d, J, e, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn9438(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	X = *(*float64)(unsafe.Add(a, uint32(b)+40))
	Fn9575(m, c+-48, d, G, X)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn9438(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
n:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9572(m, c+-48, d, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn9438(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, H, I, g, aw, ax, p, ay, az, aA, c, d, aB, aC, J int32
	var q, r, i, aD, K, h, L, e, aE, N, O, j, P, s, t, aF int32
	var aG, Q, k, R, aH, u, S, T, U, V, v, aI, W, aJ, X, l int32
	var Y, w, x, aK, aL, Z, n, aa, aM, y, ab, ac, ad, ae, z, aN int32
	var af, aO, ag, ah, A, ai, B, C, aP, aj, o, ak, al, D, aQ, aR int32
	var E, am, an, F, aS, ao, aT, f, ap, aU, aq, aV, ar, aW, aX, as int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, at, ba, bb, bc int32
	var au, G int32
	av = m.G0
	b = av - 32
	m.G0 = b
	H = l2 + 16
	I = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+96))
	if ax != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+108))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	c = p + aA
	d = Fn9485(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(aC)+108))
	q = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if q != 0 {
		goto h
	}
i:
	if p != 0 {
		goto j
	}
k:
	r = 0
	if c <= r {
		h = r
		goto d
	}
	i = r
l:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d+i))))
	if aD == 123 {
		h = i
		goto d
	}
	K = i + 1
	if c != K {
		i = K
		goto l
	}
m:
	if c <= 0 {
		goto n
	}
	O = 0
	if c != 1 {
		goto o
	}
	V = d
	v = O
p:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	W = 8
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32((aI^int32(uint32(v&65280)>>(uint(W)%32)))<<1)+uint32(_consts[29]))))
	f = aJ ^ v<<(uint(W)%32)
b:
	ap = Fn11410(m, 8819475, 22)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if ap <= 0 {
		goto q
	}
	ar = ap
r:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aW
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	aX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	as = 0
	aY = Fn5471(m, as, as, b+28, 9013264, 8552788, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(a1)
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a3 = Fn5927(m, g, base.I32_extend16_s(f&16383), a2, aY)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if 0 <= a3 {
		goto s
	}
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9438(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	G = -1
e:
	m.G0 = b + 32
	return G
f:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = I
	*(*int32)(unsafe.Add(a, uint32(b+24))) = H
	goto g
a:
	return 0
h:
	base.MemoryCopy(m, d, J+16, q)
	goto i
j:
	base.MemoryCopy(m, d+q, l1+16, p)
	goto k
u:
	if e <= 0 {
		goto v
	}
	ag = d + h
	ah = 0
	if e != 1 {
		goto w
	}
	an = ag
	F = ah
x:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(an)+1)))
	ao = 8
	aT = int32(*(*uint16)(unsafe.Add(a, uint32((aS^int32(uint32(F&65280)>>(uint(ao)%32)))<<1)+uint32(_consts[29]))))
	f = aT ^ F<<(uint(ao)%32)
	goto b
c:
	if c <= 0 {
		goto y
	}
	X = 0
	if c != 1 {
		goto z
	}
	ae = d
	z = X
A:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	af = 8
	aO = int32(*(*uint16)(unsafe.Add(a, uint32((aN^int32(uint32(z&65280)>>(uint(af)%32)))<<1)+uint32(_consts[29]))))
	f = aO ^ z<<(uint(af)%32)
	goto b
B:
	if h^-1+c == e {
		goto c
	}
	if e != 0 {
		goto u
	}
	goto c
d:
	if c == h {
		goto m
	}
	L = h + 1
	if c <= L {
		goto c
	}
	e = 0
C:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e+(d+L)))))
	if aE == 125 {
		goto B
	}
	N = e + 1
	if h^-1+c != N {
		e = N
		goto C
	}
	goto c
n:
	f = 0
	goto b
o:
	j = d
	P = c & 2147483646
	s = O
D:
	t = 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j+t))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	Q = 65280
	k = 8
	R = int32(*(*uint16)(unsafe.Add(a, uint32((aG^int32(uint32(s&Q)>>(uint(k)%32)))<<(uint(t)%32))+uint32(_consts[29]))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32((aF^int32(uint32((R^s<<(uint(k)%32))&Q)>>(uint(k)%32)))<<(uint(t)%32))+uint32(_consts[29]))))
	u = aH ^ R<<(uint(k)%32)
	S = 2
	T = j + S
	U = P - S
	if U != 0 {
		j = T
		P = U
		s = u
		goto D
	}
	if c&1 == 0 {
		f = u
		goto b
	}
	V = T
	v = u
	goto p
y:
	f = 0
	goto b
z:
	l = d
	Y = c & 2147483646
	w = X
E:
	x = 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l+x))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	Z = 65280
	n = 8
	aa = int32(*(*uint16)(unsafe.Add(a, uint32((aL^int32(uint32(w&Z)>>(uint(n)%32)))<<(uint(x)%32))+uint32(_consts[29]))))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32((aK^int32(uint32((aa^w<<(uint(n)%32))&Z)>>(uint(n)%32)))<<(uint(x)%32))+uint32(_consts[29]))))
	y = aM ^ aa<<(uint(n)%32)
	ab = 2
	ac = l + ab
	ad = Y - ab
	if ad != 0 {
		l = ac
		Y = ad
		w = y
		goto E
	}
	if c&1 == 0 {
		f = y
		goto b
	}
	ae = ac
	z = y
	goto A
v:
	f = 0
	goto b
w:
	A = ag
	ai = e & 2147483646
	B = ah
F:
	C = 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(A+C))))
	aj = 65280
	o = 8
	ak = int32(*(*uint16)(unsafe.Add(a, uint32((aP^int32(uint32(B&aj)>>(uint(o)%32)))<<(uint(C)%32))+uint32(_consts[29]))))
	al = 2
	D = A + al
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((ak^B<<(uint(o)%32))&aj)>>(uint(o)%32))^aQ)<<(uint(C)%32))+uint32(_consts[29]))))
	E = aR ^ ak<<(uint(o)%32)
	am = ai - al
	if am != 0 {
		A = D
		ai = am
		B = E
		goto F
	}
	if e&1 == 0 {
		f = E
		goto b
	}
	an = D
	F = E
	goto x
q:
	aq = 0
	Fn8924(m, aq, 8, 8553716, aq)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ar = 1440
	goto r
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9438(m, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	at = Fn5906(m, g, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if at == 0 {
		G = -1
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	Fn5905(m, at, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto H
	}
	au = 0
I:
	G = au
	goto e
s:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	if a5 == 0 {
		goto G
	}
	goto t
H:
	au = -1
	goto I
}
func Fn6129(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, c, u, v, h, j, k, w, x, l, y, z, A, n, B, i int32
	var C, D, b, d, E, F, G, e, H, I, f, J, o, p, q, r int32
	var K, L, N, g, O, s int32
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if j == 0 {
		goto f
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h-24))))
	if z != 0 {
		goto g
	}
	n = 0
h:
	Fn6130(m, c+8, j, n, 9355702)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, _consts[32]))
	g = N
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if O&64 != 0 {
		goto j
	}
	s = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
c:
	m.G0 = c + 16
	return
e:
	Fn9523(m)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto c
	}
a:
	return
f:
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	if k != 0 {
		goto l
	}
m:
	l = 0
	Fn11869(m, l, 8491073, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
l:
	w = *(*int32)(unsafe.Add(a, uint32(k)+16))
	x = *(*int32)(unsafe.Add(a, _consts[31]))
	if w == x {
		goto c
	}
	goto m
g:
	A = *(*int32)(unsafe.Add(a, uint32(h-32)))
	n = A
	goto h
i:
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(i+C)+16)) = uint8(D)
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(E) <= uint32(d) {
		goto n
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if F&64 != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if G != 1 {
		goto d
	}
	e = Fn9490(m, b, 1, d, 24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I & -513
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	g = e
	goto b
n:
	g = b
	goto b
d:
	f = Fn9485(m, d&-8+24)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(o) {
		goto o
	}
	p = o
p:
	q = p + 1
	if q != 0 {
		goto q
	}
r:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if K&64 == 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	g = f
	goto b
o:
	p = d
	goto p
q:
	r = 16
	base.MemoryCopy(m, f+r, b+r, q)
	goto r
s:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = L - 1
	goto t
j:
	s = 6
	goto k
}
func Fn6324(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s, t, u, v, w, f, d int32
	var e, x, g, h, y, c, z, A, B, C, D, E, F, G, i, H int32
	var I int64
	_, _, _ = q, u, D
	j = m.G0
	b = j - 304
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	l = Fn9560(m, k, 9289584, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if o == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[34]))
	if p == 2 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if t != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8826753
	u = Fn9111(m, b+48, 256, 8462089, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn6315(m, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 304
	return
a:
	return
c:
	f = *(*int32)(unsafe.Add(a, _consts[33]))
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	e = Fn9485(m, d&-8+24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	g = e + 16
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(d+g))) = uint8(h)
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if y == h {
		goto b
	}
	c = Fn9460(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(A)
	I = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	B = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	D = Fn11407(m, c, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	i = G - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8826753
	q = Fn9111(m, b+48, 256, 8776032, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn6317(m, 2, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
f:
	base.MemoryCopy(m, g, f+16, d)
	goto g
}
func Fn6497(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Y, b, Z, aa, ab, ac, ad, ae, af, ag, w, x, y, f, ah, z int32
	var p, A, c, B, ai, aj, d, q, g, ak, C, D, k, r, E, h int32
	var s, F, al, am, G, an, H, e, t, i, ao, I, J, l, u, K int32
	var j, v, L, ap, aq, N, ar, O, as, at, P, au, av, Q, aw, ax int32
	var ay int32
	var R, n, S, T, az, U, o, V, W, aA, X int64
	_, _ = ai, as
	Y = m.G0
	b = Y - 32
	m.G0 = b
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	aa = Fn9560(m, Z, 8514385, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == -1 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ae != 64 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(w) <= 47 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	y = w - 48
	f = Fn9485(m, y&-8+24)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	z = f + 16
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	R = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	A = m.G0
	c = (A - 448) & -64
	m.G0 = c
	if 48 <= uint64(R) {
		goto f
	}
	Q = -1
g:
	m.G0 = A
	if Q != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(z+ax-48))) = uint8(ay)
b:
	m.G0 = b + 32
	return
a:
	return
c:
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn6476(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
d:
	af = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn9536(m, af, 2, 8748165, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	B = 0
	ai = Fn27351(m, c - -64, B, B, 24)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = c - -64
	q = d + 96
	g = d + 352
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	C = d - -64
	D = d + 72
	k = p
	n = 32
	r = ak
i:
	E = q + r
	h = 256 - r
	S = base.I64_extend_i32_u(h)
	if uint64(n) <= uint64(S) {
		goto j
	}
	if h != 0 {
		goto k
	}
l:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = am + h
	T = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(C))) = T + 128
	az = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(D))) = az + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(T)))
	Fn27348(m, d, q)
	a = m.M
	G = 128
	base.MemoryCopy(m, q, d+224, G)
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	H = an - G
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	U = n - S
	if U != 0 {
		k = k + h
		n = U
		r = H
		goto i
	}
m:
	e = c - -64
	t = e + 96
	i = e + 352
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	I = e - -64
	J = e + 72
	l = x + 32
	o = 32
	u = ao
n:
	K = t + u
	j = 256 - u
	V = base.I64_extend_i32_u(j)
	if uint64(o) <= uint64(V) {
		goto o
	}
	if j != 0 {
		goto p
	}
q:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aq + j
	W = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(I))) = W + 128
	aA = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(J))) = aA + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(W)))
	Fn27348(m, e, t)
	a = m.M
	N = 128
	base.MemoryCopy(m, t, e+224, N)
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	O = ar - N
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	X = o - V
	if X != 0 {
		l = l + j
		o = X
		u = O
		goto n
	}
r:
	as = Fn27353(m, c - -64, c+32, 24)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	P = 32
	au = Fn27337(m, z, p+P, R-32, c+P, p, x)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Q = au
	goto g
j:
	s = base.I32_wrap_i64(n)
	if s != 0 {
		goto s
	}
t:
	F = d + 352
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = al + s
	goto m
s:
	base.MemoryCopy(m, E, k, s)
	goto t
k:
	base.MemoryCopy(m, E, k, h)
	goto l
o:
	v = base.I32_wrap_i64(o)
	if v != 0 {
		goto u
	}
v:
	L = e + 352
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + v
	goto r
u:
	base.MemoryCopy(m, K, l, v)
	goto v
p:
	base.MemoryCopy(m, K, l, j)
	goto q
h:
	Fn9438(m, f)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn6758(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, c, t, u, v, j, w, x, f, y, z, k, A, B, C int32
	var D, E, F, l, G, n, H, I, g, h, d, i, o, J, K, e int32
	var L, p, N, q, r, O int32
	var P int64
	s = m.G0
	b = s - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = 47
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto e
	}
	j = c - 4168
	w = Fn6721(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c-4152)))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if y&64 != 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
	k = 262
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	A = *(*int32)(unsafe.Add(a, uint32(c-4144)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = Fn9570(m, l1, C, 2, b, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if F == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	n = G - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	if D == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = c - 4104
	d = Fn27955(m, h)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c-4124)))
	if i == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if o == 0 {
		goto d
	}
	J = Fn11779(m, i+16, o, b+47, 1, h, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = J
h:
	*(*int32)(unsafe.Add(a, uint32(g-4124))) = q
	r = 4140
	P = *(*int64)(unsafe.Add(a, uint32(c-r)))
	*(*int64)(unsafe.Add(a, uint32(g-r))) = P
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(g-4168))) = O
b:
	m.G0 = b + 48
	return
e:
	Fn9523(m)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto b
	}
a:
	return
f:
	k = 6
	goto g
d:
	e = Fn9485(m, d&-8+24)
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
		goto i
	}
j:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(d+p))) = uint8(N)
	q = e
	goto h
i:
	base.MemoryCopy(m, p, h, d)
	goto j
}
func Fn6829(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, d, t, u, v, e, i, c, l, w, x, y, n, f, j, o int32
	var g, b, h, k, z, A, B, p, C, D, q, E, F, G, r, H int32
	var I, J int32
	s = m.G0
	d = s - 16
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	u = Fn9560(m, t, 8719175, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 <= e {
		goto e
	}
f:
	w = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn9536(m, w, 1, 8844894, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
a:
	return
g:
	y = *(*int32)(unsafe.Add(a, uint32(i-12)))
	n = y << 1 & 4
	f = *(*int32)(unsafe.Add(a, uint32(c+n)))
	if e == 0 {
		b = f
		goto c
	}
	if f == 0 {
		b = f
		goto c
	}
	j = 1
	o = f
h:
	g = *(*int32)(unsafe.Add(a, uint32(o+(n^4))))
	if g == 0 {
		b = g
		goto c
	}
	if j < e {
		j = j + 1
		o = g
		goto h
	}
	b = g
c:
	if b != 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn9536(m, I, 1, 8480633, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(i-24)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e < l {
		goto g
	}
	goto f
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != 0 {
		goto j
	}
k:
	if h != 0 {
		goto l
	}
m:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z == b {
		goto n
	}
o:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A == b {
		goto p
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l - 1
	p = i - 20
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == C {
		goto r
	}
s:
	Fn11796(m, b+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	r = G - 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	if r != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = h
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	goto o
p:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	goto q
r:
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = D - 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	if q == 0 {
		goto t
	}
d:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto s
t:
	Fn9438(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7011(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, d, o, p, b, q, j, r, e, s, t, u, v, w, f, x int32
	var g, y, z, k, A, h, B, i, C, D, l, E, c, F, G, H int32
	_ = v
	n = m.G0
	d = n - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(b-48)))
	if q == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b-40)))
	if e&15 == 0 {
		goto e
	}
	if e&2 != 0 {
		goto f
	}
	if e&4 != 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(b-36)))
	if c != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	H = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
a:
	m.G0 = d + 16
	return
c:
	Fn9523(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto a
	}
b:
	return
d:
	j = 0
	Fn11869(m, j, 8922423, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	u = *(*int32)(unsafe.Add(a, _consts[25]))
	v = Fn10001(m, u, 0, 9229936, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(b-72)))
	x = *(*int32)(unsafe.Add(a, uint32(b-68)))
	g = *(*int32)(unsafe.Add(a, uint32(b+-64)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if g&65280 != 0 {
		goto i
	}
	k = g
j:
	if k&255 == 6 {
		goto a
	}
	Fn11638(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
i:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	k = z
	goto j
g:
	h = *(*int32)(unsafe.Add(a, uint32(b-88)))
	B = *(*int32)(unsafe.Add(a, uint32(b-84)))
	i = *(*int32)(unsafe.Add(a, uint32(b-80)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if i&65280 != 0 {
		goto k
	}
	l = i
l:
	if l&255 == 6 {
		goto a
	}
	Fn11638(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
k:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	l = D
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 == 0 {
		G = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
}
func Fn7054(m *base.Module, l0 int32) {
	a := m.M
	var q, r, h, s, i, t, u, v, f, w, x, y, z, A, j, B int32
	var C, k, g, D, d, E, F, l, G, H, e, I, b, J, n, K int32
	var L, N, O, c, P, o, Q, R, S, T, U int32
	var p int64
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto g
	}
	h = l0 - 120
	Fn6971(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0-96)))
	if i != 0 {
		goto h
	}
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0-112))))
	if u != 0 {
		goto j
	}
k:
	f = l0 - 48
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w != 7 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	Fn11459(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0-32))))
	if z == 0 {
		goto e
	}
	Fn11796(m, l0-40)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j&-2 == 2 {
		goto l
	}
	k = j
m:
	if k&-2 != 8 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	if g != 0 {
		goto n
	}
o:
	d = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	if d == 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if E&64 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	l = F - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto b
	}
	Fn9438(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if H&-2 != 10 {
		goto f
	}
	e = l0 - 40
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if I == 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	if b == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	n = J - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n == 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if L&-1008 != 0 {
		goto d
	}
	Fn11207(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	Fn9622(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	if c == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	o = P - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if R&-1008 != 0 {
		goto c
	}
	Fn11207(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	p = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(e))) = p
f:
	Fn11595(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = m.G0
	m.G0 = U + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	Fn11459(m, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto i
j:
	Fn11796(m, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto k
l:
	Fn11796(m, l0-16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	k = C
	goto m
n:
	D = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = D - 1
	goto o
p:
	Fn11591(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto d
q:
	Fn11591(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7125(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, z, c, p, q, A, r, n, s, t, B, C, b, D, e, E int32
	var u, F, G, H, I, J, g, o, K, v, w, L, N, O, h, x int32
	var y, d, P, Q, R, i, j, k, l, S int32
	f = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(p-3) <= 4294967293 {
		goto e
	}
	r = l0 + 48
	n = 9
	s = 6
	t = 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 10 {
		goto f
	}
	b = r
g:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if D != 7 {
		i = b
		j = n
		k = s
		l = t
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 2 <= uint32(E) {
		goto h
	}
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	g = J
j:
	if p == 1 {
		goto k
	}
	o = l0 - -64
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K == 4 {
		goto l
	}
	w = 2
	L = Fn9548(m, o, c+12, w)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		i = o
		j = n
		k = 0
		l = w
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = O
m:
	switch h&-9 - 1 {
	case 0:
		d = 5609
		goto c
	case 1:
		goto n
	default:
	case 4:
		goto o
	case 5:
		goto p
	}
k:
	d = 5613
c:
	P = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(P) <= 1 {
		goto q
	}
	Fn11339(m, g, d, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
r:
	m.G0 = c + 16
	return
b:
	Fn9525(m, j, l, 0, k, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto r
e:
	q = 1
	Fn9524(m, q, 2)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		i = f
		j = q
		k = f
		l = f
		goto b
	}
a:
	return
f:
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	b = C + 8
	goto g
h:
	u = Fn11278(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if G&64 != 0 {
		g = u
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H - 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if I != 7 {
		i = b
		j = n
		k = s
		l = t
		goto b
	}
	goto i
l:
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	h = v
	goto m
o:
	d = 5612
	goto c
p:
	if h&8 != 0 {
		goto s
	}
	y = 5607
t:
	d = y
	goto c
n:
	if h&8 != 0 {
		goto u
	}
	x = 5611
v:
	d = x
	goto c
u:
	x = 5610
	goto v
s:
	y = 5608
	goto t
q:
	Fn11338(m, g, 309, d, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7131(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, z, c, p, q, A, r, n, s, t, B, C, b, D, e, E int32
	var u, F, G, H, I, J, g, o, K, v, w, L, N, O, h, x int32
	var y, d, P, Q, R, i, j, k, l, S int32
	f = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(p-3) <= 4294967293 {
		goto e
	}
	r = l0 + 48
	n = 9
	s = 6
	t = 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 10 {
		goto f
	}
	b = r
g:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if D != 7 {
		i = b
		j = n
		k = s
		l = t
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 2 <= uint32(E) {
		goto h
	}
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	g = J
j:
	if p == 1 {
		goto k
	}
	o = l0 - -64
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K == 4 {
		goto l
	}
	w = 2
	L = Fn9548(m, o, c+12, w)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		i = o
		j = n
		k = 0
		l = w
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = O
m:
	switch h&-9 - 1 {
	case 0:
		d = 5614
		goto c
	case 1:
		goto n
	default:
	case 4:
		goto o
	case 5:
		goto p
	}
k:
	d = 5620
c:
	P = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(P) <= 1 {
		goto q
	}
	Fn11339(m, g, d, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
r:
	m.G0 = c + 16
	return
b:
	Fn9525(m, j, l, 0, k, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto r
e:
	q = 1
	Fn9524(m, q, 2)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		i = f
		j = q
		k = f
		l = f
		goto b
	}
a:
	return
f:
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	b = C + 8
	goto g
h:
	u = Fn11278(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if G&64 != 0 {
		g = u
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H - 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if I != 7 {
		i = b
		j = n
		k = s
		l = t
		goto b
	}
	goto i
l:
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	h = v
	goto m
o:
	d = 5619
	goto c
p:
	if h&8 != 0 {
		goto s
	}
	y = 5618
t:
	d = y
	goto c
n:
	if h&8 != 0 {
		goto u
	}
	x = 5616
v:
	d = x
	goto c
u:
	x = 5615
	goto v
s:
	y = 5617
	goto t
q:
	Fn11338(m, g, 309, d, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7139(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, z, c, p, q, A, r, n, s, t, B, C, b, D, e, E int32
	var u, F, G, H, I, J, g, o, K, v, w, L, N, O, h, x int32
	var y, d, P, Q, R, i, j, k, l, S int32
	f = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(p-3) <= 4294967293 {
		goto e
	}
	r = l0 + 48
	n = 9
	s = 6
	t = 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 10 {
		goto f
	}
	b = r
g:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if D != 7 {
		i = b
		j = n
		k = s
		l = t
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 2 <= uint32(E) {
		goto h
	}
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	g = J
j:
	if p == 1 {
		goto k
	}
	o = l0 - -64
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K == 4 {
		goto l
	}
	w = 2
	L = Fn9548(m, o, c+12, w)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		i = o
		j = n
		k = 0
		l = w
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = O
m:
	switch h&-9 - 1 {
	case 0:
		d = 5609
		goto c
	case 1:
		goto n
	default:
	case 4:
		goto o
	case 5:
		goto p
	}
k:
	d = 5613
c:
	P = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(P) <= 1 {
		goto q
	}
	Fn11339(m, g, d, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
r:
	m.G0 = c + 16
	return
b:
	Fn9525(m, j, l, 0, k, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto r
e:
	q = 1
	Fn9524(m, q, 2)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		i = f
		j = q
		k = f
		l = f
		goto b
	}
a:
	return
f:
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	b = C + 8
	goto g
h:
	u = Fn11278(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if G&64 != 0 {
		g = u
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H - 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if I != 7 {
		i = b
		j = n
		k = s
		l = t
		goto b
	}
	goto i
l:
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	h = v
	goto m
o:
	d = 5612
	goto c
p:
	if h&8 != 0 {
		goto s
	}
	y = 5607
t:
	d = y
	goto c
n:
	if h&8 != 0 {
		goto u
	}
	x = 5611
v:
	d = x
	goto c
u:
	x = 5610
	goto v
s:
	y = 5608
	goto t
q:
	Fn11338(m, g, 309, d, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7140(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, z, c, p, q, A, r, n, s, t, B, C, b, D, e, E int32
	var u, F, G, H, I, J, g, o, K, v, w, L, N, O, h, x int32
	var y, d, P, Q, R, i, j, k, l, S int32
	f = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(p-3) <= 4294967293 {
		goto e
	}
	r = l0 + 48
	n = 9
	s = 6
	t = 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 10 {
		goto f
	}
	b = r
g:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if D != 7 {
		i = b
		j = n
		k = s
		l = t
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 2 <= uint32(E) {
		goto h
	}
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	g = J
j:
	if p == 1 {
		goto k
	}
	o = l0 - -64
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K == 4 {
		goto l
	}
	w = 2
	L = Fn9548(m, o, c+12, w)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		i = o
		j = n
		k = 0
		l = w
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = O
m:
	switch h&-9 - 1 {
	case 0:
		d = 5614
		goto c
	case 1:
		goto n
	default:
	case 4:
		goto o
	case 5:
		goto p
	}
k:
	d = 5620
c:
	P = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(P) <= 1 {
		goto q
	}
	Fn11339(m, g, d, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
r:
	m.G0 = c + 16
	return
b:
	Fn9525(m, j, l, 0, k, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto r
e:
	q = 1
	Fn9524(m, q, 2)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		i = f
		j = q
		k = f
		l = f
		goto b
	}
a:
	return
f:
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	b = C + 8
	goto g
h:
	u = Fn11278(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if G&64 != 0 {
		g = u
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H - 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if I != 7 {
		i = b
		j = n
		k = s
		l = t
		goto b
	}
	goto i
l:
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	h = v
	goto m
o:
	d = 5619
	goto c
p:
	if h&8 != 0 {
		goto s
	}
	y = 5618
t:
	d = y
	goto c
n:
	if h&8 != 0 {
		goto u
	}
	x = 5616
v:
	d = x
	goto c
u:
	x = 5615
	goto v
s:
	y = 5617
	goto t
q:
	Fn11338(m, g, 309, d, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7141(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, z, c, p, q, A, r, n, s, t, B, C, b, D, e, E int32
	var u, F, G, H, I, J, g, o, K, v, w, L, N, O, h, x int32
	var y, d, P, Q, R, i, j, k, l, S int32
	f = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(p-3) <= 4294967293 {
		goto e
	}
	r = l0 + 48
	n = 9
	s = 6
	t = 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 10 {
		goto f
	}
	b = r
g:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if D != 7 {
		i = b
		j = n
		k = s
		l = t
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 2 <= uint32(E) {
		goto h
	}
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	g = J
j:
	if p == 1 {
		goto k
	}
	o = l0 - -64
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K == 4 {
		goto l
	}
	w = 2
	L = Fn9548(m, o, c+12, w)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		i = o
		j = n
		k = 0
		l = w
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = O
m:
	switch h&-9 - 1 {
	case 0:
		d = 5621
		goto c
	case 1:
		goto n
	default:
	case 4:
		goto o
	case 5:
		goto p
	}
k:
	d = 5627
c:
	P = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(P) <= 1 {
		goto q
	}
	Fn11339(m, g, d, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
r:
	m.G0 = c + 16
	return
b:
	Fn9525(m, j, l, 0, k, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto r
e:
	q = 1
	Fn9524(m, q, 2)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		i = f
		j = q
		k = f
		l = f
		goto b
	}
a:
	return
f:
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	b = C + 8
	goto g
h:
	u = Fn11278(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if G&64 != 0 {
		g = u
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H - 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if I != 7 {
		i = b
		j = n
		k = s
		l = t
		goto b
	}
	goto i
l:
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	h = v
	goto m
o:
	d = 5626
	goto c
p:
	if h&8 != 0 {
		goto s
	}
	y = 5625
t:
	d = y
	goto c
n:
	if h&8 != 0 {
		goto u
	}
	x = 5623
v:
	d = x
	goto c
u:
	x = 5622
	goto v
s:
	y = 5624
	goto t
q:
	Fn11338(m, g, 309, d, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7149(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, z, c, p, q, A, r, n, s, t, B, C, b, D, e, E int32
	var u, F, G, H, I, J, g, o, K, v, w, L, N, O, h, x int32
	var y, d, P, Q, R, i, j, k, l, S int32
	f = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(p-3) <= 4294967293 {
		goto e
	}
	r = l0 + 48
	n = 9
	s = 6
	t = 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 10 {
		goto f
	}
	b = r
g:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if D != 7 {
		i = b
		j = n
		k = s
		l = t
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 2 <= uint32(E) {
		goto h
	}
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	g = J
j:
	if p == 1 {
		goto k
	}
	o = l0 - -64
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K == 4 {
		goto l
	}
	w = 2
	L = Fn9548(m, o, c+12, w)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		i = o
		j = n
		k = 0
		l = w
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = O
m:
	switch h&-9 - 1 {
	case 0:
		d = 5628
		goto c
	case 1:
		goto n
	default:
	case 4:
		goto o
	case 5:
		goto p
	}
k:
	d = 5634
c:
	P = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(P) <= 1 {
		goto q
	}
	Fn11339(m, g, d, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
r:
	m.G0 = c + 16
	return
b:
	Fn9525(m, j, l, 0, k, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto r
e:
	q = 1
	Fn9524(m, q, 2)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		i = f
		j = q
		k = f
		l = f
		goto b
	}
a:
	return
f:
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	b = C + 8
	goto g
h:
	u = Fn11278(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if G&64 != 0 {
		g = u
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H - 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if I != 7 {
		i = b
		j = n
		k = s
		l = t
		goto b
	}
	goto i
l:
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	h = v
	goto m
o:
	d = 5633
	goto c
p:
	if h&8 != 0 {
		goto s
	}
	y = 5632
t:
	d = y
	goto c
n:
	if h&8 != 0 {
		goto u
	}
	x = 5630
v:
	d = x
	goto c
u:
	x = 5629
	goto v
s:
	y = 5631
	goto t
q:
	Fn11338(m, g, 309, d, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7230(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, b, i, R, x, j, y, k, e, z, A, S, l, T, U, B int32
	var f, n, C, D, V, o, p, c, q, W, E, r, F, s, g, G int32
	var H, X, t, Y, Z, I, h, u, J, K, aa, v, w, d, ab, L int32
	var N, O, P int32
	Q = m.G0
	b = Q - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != 0 {
		R = *(*int32)(unsafe.Add(a, uint32(i)+12))
		p = i + 16
		c = R
	} else {
		x = b + 31
		j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if j < 0 {
			y = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(y)
			k = b + 30
			e = y - j
			for {
				z = 10
				A = base.I32_div_u_s(e, z)
				S = e - A*z | 48
				*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(S)
				l = k - 1
				if 9 < uint32(e) {
					k = l
					e = A
					continue
				}
				break
				break
			}
			T = 45
			*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(T)
			o = l
		} else {
			U = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(U)
			B = x
			f = j
			for {
				n = B - 1
				C = 10
				D = base.I32_div_u_s(f, C)
				V = f - D*C | 48
				*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(V)
				if 9 < uint32(f) {
					B = n
					f = D
					continue
				}
				break
				break
			}
			o = n
		}
		p = o
		c = x - o
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if q != 0 {
		W = *(*int32)(unsafe.Add(a, uint32(q)+12))
		w = q + 16
		d = W
	} else {
		E = b + 19
		r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if r < 0 {
			F = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(F)
			s = b + 18
			g = F - r
			for {
				G = 10
				H = base.I32_div_u_s(g, G)
				X = g - H*G | 48
				*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(X)
				t = s - 1
				if 9 < uint32(g) {
					s = t
					g = H
					continue
				}
				break
				break
			}
			Y = 45
			*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(Y)
			v = t
		} else {
			Z = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(Z)
			I = E
			h = r
			for {
				u = I - 1
				J = 10
				K = base.I32_div_u_s(h, J)
				aa = h - K*J | 48
				*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aa)
				if 9 < uint32(h) {
					I = u
					h = K
					continue
				}
				break
				break
			}
			v = u
		}
		w = v
		d = E - v
	}
	if p == w {
		P = 0
	} else {
		ab = base.B2i32(uint32(c) < uint32(d))
		if uint32(c) < uint32(d) {
			L = c
		} else {
			L = d
		}
		N = Fn27942(m, p, w, L)
		a = m.M
		if N != 0 {
			O = N
		} else {
			O = base.B2i32(uint32(d) < uint32(c)) - ab
		}
		P = O
	}
	m.G0 = b + 32
	return P
}
func Fn7271(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, b, g, N, t, h, u, i, c, v, w, O, j, P, Q, x int32
	var d, k, y, z, R, l, A, B, n, S, C, o, D, p, e, E int32
	var F, T, q, U, V, G, f, r, H, I, W, s, J, K, X int32
	L = m.G0
	b = L - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(g)+12))
		A = g + 16
		B = N
	} else {
		t = b + 31
		h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if h < 0 {
			u = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(u)
			i = b + 30
			c = u - h
			for {
				v = 10
				w = base.I32_div_u_s(c, v)
				O = c - w*v | 48
				*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(O)
				j = i - 1
				if 9 < uint32(c) {
					i = j
					c = w
					continue
				}
				break
				break
			}
			P = 45
			*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(P)
			l = j
		} else {
			Q = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(Q)
			x = t
			d = h
			for {
				k = x - 1
				y = 10
				z = base.I32_div_u_s(d, y)
				R = d - z*y | 48
				*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(R)
				if 9 < uint32(d) {
					x = k
					d = z
					continue
				}
				break
				break
			}
			l = k
		}
		A = l
		B = t - l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if n != 0 {
		S = *(*int32)(unsafe.Add(a, uint32(n)+12))
		J = n + 16
		K = S
	} else {
		C = b + 19
		o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if o < 0 {
			D = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(D)
			p = b + 18
			e = D - o
			for {
				E = 10
				F = base.I32_div_u_s(e, E)
				T = e - F*E | 48
				*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(T)
				q = p - 1
				if 9 < uint32(e) {
					p = q
					e = F
					continue
				}
				break
				break
			}
			U = 45
			*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(U)
			s = q
		} else {
			V = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(V)
			G = C
			f = o
			for {
				r = G - 1
				H = 10
				I = base.I32_div_u_s(f, H)
				W = f - I*H | 48
				*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(W)
				if 9 < uint32(f) {
					G = r
					f = I
					continue
				}
				break
				break
			}
			s = r
		}
		J = s
		K = C - s
	}
	X = Fn7940(m, A, B, J, K, l2)
	a = m.M
	m.G0 = b + 32
	return X
}
func Fn7312(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, r, H, g, I, s, J, K, j, t, u, L, N, O int32
	var P, Q, R, e, k, S, T, l, U, V, v, w, c, d, W, x int32
	var X, n, o, y, z, A, h, B, i, C, Y, Z, aa, f, D, ab int32
	var ac, p, q, E, ad, ae, af int32
	var ag, ah int64
	F = m.G0
	b = F - 96
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if G != 2 {
		goto g
	}
	s = l0 + 48
	J = Fn9627(m, s, b+32, b+12, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto h
	}
	Fn9622(m, b+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if O != 7 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 80
	if l0 == 0 {
		goto d
	}
	e = l0
j:
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if S == 8 {
		goto k
	}
	if k != 0 {
		w = k
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l != 0 {
		goto m
	}
n:
	v = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if v != 0 {
		e = v
		goto j
	}
d:
	w = 0
l:
	c = w
o:
	if c == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d == 0 {
		goto e
	}
	if c != d {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
e:
	Y = Fn10030(m, b+32, b+12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	switch aa {
	case 0:
		goto b
	default:
	case 10:
		goto r
	}
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = af
	ah = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ah
b:
	m.G0 = b + 96
	return
g:
	r = 2
	Fn9524(m, r, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = 0
	Fn9525(m, 1, g, g, g, g)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto b
	}
a:
	return
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j != 0 {
		goto s
	}
	t = 9
t:
	if j != 0 {
		goto u
	}
	u = 12
v:
	Fn9525(m, t, 1, j, u, s)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
s:
	t = 2
	goto t
u:
	u = 0
	goto v
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9525(m, 9, 2, P, 6, l0 - -64)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
k:
	T = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c = T
	goto o
m:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if U != 1 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if V != 0 {
		goto d
	}
	goto n
p:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if W&1 != 0 {
		goto w
	}
	A = c
x:
	h = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(h == d)
	if h == d {
		i = B
		goto f
	}
	if h != 0 {
		A = h
		goto x
	}
	i = B
f:
	C = i
y:
	if C == 0 {
		goto e
	}
	goto q
w:
	x = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if x == 0 {
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+288))
	n = X
	o = x - 1
A:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	z = base.B2i32(y == d)
	if y == d {
		i = z
		goto f
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto A
	}
	i = z
	goto f
z:
	C = 0
	goto y
r:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if D == 1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = D - 1
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	E = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	ad = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	if E&65280 == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ae + 1
	goto c
B:
	ag = *(*int64)(unsafe.Add(a, uint32(f)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	Fn9481(m, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7363(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, A, b, B, j, C, e, D, E, k, l, F, n, f, G, H int32
	var o, p, I, q, r, s, t, u, v, J, g, w, x, y, d, K int32
	var h, L, N, O, c, P, Q, R, S, T, U, z int32
	i = 0
	A = m.G0
	b = A - 128
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 2 {
		goto d
	}
	e = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 6 {
		goto e
	}
	k = 1
	l = Fn9542(m, e, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l == 0 {
		q = e
		r = k
		goto f
	}
	n = l
g:
	f = l0 - -64
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 6 {
		goto h
	}
	o = 2
	p = Fn9542(m, f, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if p != 0 {
		g = p
		goto c
	}
	q = f
	r = o
f:
	s = 4
	t = q
	u = r
	v = 9
i:
	Fn9525(m, v, u, 0, s, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = b + 128
	return
c:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(b)+123)) = uint8(w)
	base.MemoryFill(m, b|1, int32(36), int32(122))
	y = 123
	if uint32(y) <= uint32(x) {
		goto j
	}
	d = x
k:
	if d != 0 {
		goto l
	}
m:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(d+b))) = uint8(K)
	h = Fn7362(m, n+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if h == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if U&64 != 0 {
		goto o
	}
	z = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	goto b
d:
	j = 2
	Fn9524(m, j, j)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		s = 0
		t = i
		u = i
		v = 1
		goto i
	}
a:
	return
e:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	n = E
	goto g
h:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	g = H
	goto c
j:
	d = y
	goto k
l:
	base.MemoryCopy(m, b, g+16, d)
	goto m
n:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	c = Fn9459(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	if O != 42 {
		goto q
	}
	if N&255 == 48 {
		Q = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(Q)
		R = 12586
		*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(R)
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
		goto b
	}
q:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(S)
	T = 12330
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
o:
	z = 6
	goto p
}
func Fn7364(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, w, b, x, g, y, d, z, A, h, i, B, j, e, C, D int32
	var k, l, E, n, o, p, q, r, s, F, t, u, v, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa int32
	var c int64
	f = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 2 {
		goto d
	}
	d = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto e
	}
	h = 1
	i = Fn9542(m, d, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if i == 0 {
		n = d
		o = h
		goto f
	}
	j = i
g:
	e = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C == 6 {
		goto h
	}
	k = 2
	l = Fn9542(m, e, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l != 0 {
		t = l
		goto b
	}
	n = e
	o = k
f:
	p = 9
	q = n
	r = o
	s = 4
i:
	Fn9525(m, p, r, 0, s, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	m.G0 = b + 48
	return
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	u = 16
	v = Fn27792(m, j+u, t+u, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if v == 0 {
		goto j
	}
	H = Fn11253(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9572(m, l1, 8970349, 6, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9572(m, l1, 8673764, 6, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9572(m, l1, 8580345, 7, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9572(m, l1, 8415167, 7, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9572(m, l1, 8644252, 6, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9572(m, l1, 8621146, 7, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9572(m, l1, 8415049, 7, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9572(m, l1, 8415041, 7, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn9577(m, l1, 8914205, 8, v)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
d:
	g = 2
	Fn9524(m, g, g)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		p = 1
		q = f
		r = f
		s = 0
		goto i
	}
a:
	return
e:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	j = A
	goto g
h:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	t = D
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn7451(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, q, L, r, N, d, s, O, t, P, e, u, Q, v, w, f int32
	var x, y, b, g, z, h, R, S, A, i, j, k, B, C, D, l int32
	var E, n, T, U, V, W, X, F, G, o, H, I, p, J, K int32
	c = *(*int32)(unsafe.Add(a, _consts[40]))
	if c != 0 {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, _consts[41]))
	if d != 0 {
		goto i
	}
j:
	if l0 != 0 {
		goto k
	}
l:
	return
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q&64 != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	r = L - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	if q&128 != 0 {
		goto m
	}
	Fn9438(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
a:
	*(*int32)(unsafe.Add(a, _consts[40])) = 0
	goto h
m:
	Fn27978(m, c)
	a = m.M
	goto a
d:
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s&64 != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	t = O - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto b
	}
	if s&128 != 0 {
		goto n
	}
	Fn9438(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
b:
	*(*int32)(unsafe.Add(a, _consts[41])) = 0
	goto j
n:
	Fn27978(m, d)
	a = m.M
	goto b
k:
	if l1 != 0 {
		goto o
	}
	o = 0
p:
	H = o << 2
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[42])))
	if I != 0 {
		goto q
	}
e:
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[42]))) = 0
	K = o + 1
	if K != 1024 {
		o = K
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 0
	goto l
o:
	if l2 == 0 {
		goto r
	}
	e = l1
	u = -2128831035
s:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	v = Q ^ u*16777619
	w = e + 1
	if uint32(w) < uint32(l1+l2) {
		e = w
		u = v
		goto s
	}
	f = v
t:
	x = f & 1023 << 2
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[42])))
	if y != 0 {
		goto u
	}
v:
	return
r:
	f = -2128831035
	goto t
u:
	g = y
	h = x + 25642492
	b = g
	z = h
w:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if f != R {
		goto c
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if l2 != S {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = 0
	if l2 == i {
		n = i
		goto f
	}
	j = l1
	k = A
	B = l2
x:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if C == D {
		goto y
	}
	n = C - D
f:
	if n != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(z))) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U == A {
		goto z
	}
	W = *(*int32)(unsafe.Add(a, _consts[43]))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	F = W - (l2 + X) - 34
A:
	*(*int32)(unsafe.Add(a, _consts[43])) = F
	Fn27978(m, b)
	a = m.M
B:
	goto v
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if G != 0 {
		g = G
		h = b + 12
		b = g
		z = h
		goto w
	}
	goto B
y:
	l = 1
	E = B - l
	if E != 0 {
		j = j + l
		k = k + l
		B = E
		goto x
	}
	n = i
	goto f
z:
	V = *(*int32)(unsafe.Add(a, _consts[43]))
	F = V - l2 - 33
	goto A
q:
	p = I
C:
	J = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn27978(m, p)
	a = m.M
	if J != 0 {
		p = J
		goto C
	}
	goto e
	goto e
}
func Fn7812(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, B, b, l, C, n, D, E, d, F, G, H, I, o, p, q int32
	var r, e, s, J, K, t, L, N, f, O, u, v, P, Q, R, g int32
	var w, x, S, T, U, y, V, z, A, h, i, j, k, W int32
	var X, Y int64
	c = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l&-2 != 2 {
		goto e
	}
	n = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 9 {
		goto f
	}
g:
	o = 1
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	if p != 0 {
		goto h
	}
	q = 9
i:
	if p != 0 {
		goto j
	}
	r = 14
k:
	h = q
	i = n
	j = o
	k = r
b:
	Fn9525(m, h, j, 0, k, i)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
l:
	m.G0 = b + 32
	return
e:
	Fn9524(m, 2, 3)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		h = 1
		i = c
		j = c
		k = 0
		goto b
	}
a:
	return
c:
	e = l0 - -64
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if J == 4 {
		goto m
	}
	t = 2
	L = Fn9548(m, e, b+28, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		z = e
		A = t
		goto d
	}
n:
	if l != 2 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	Y = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
p:
	Fn9208(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn9238(m, s, 4, 0, b+8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto q
	}
	y = 3
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	Fn9211(m, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto l
f:
	E = *(*int32)(unsafe.Add(a, _consts[44]))
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E == F {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[45]))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if G == H {
		goto c
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto g
h:
	q = o
	goto i
j:
	r = 0
	goto k
d:
	h = 9
	i = z
	j = A
	k = 0
	goto b
m:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	goto n
o:
	f = l0 + 80
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if O == 4 {
		goto s
	}
	v = 3
	P = Fn9548(m, f, b+24, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		z = f
		A = v
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = R
t:
	X = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	w = 1000000
	x = base.I32_div_s(g, w)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X + base.I64_extend_i32_s(x)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_s(g - x*w)
	goto p
s:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	g = u
	goto t
q:
	y = 2
	goto r
}
func Fn7856(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, ad, e, y, z, ae, p, af, ag, A, B, ah, j, C, q, ai int32
	var D, E, aj, ak, F, G, H, I, J, K, L, al, am, g, f, c int32
	var an, b, ao, r, N, k, s, O, P, ap, t, Q, aq, R, ar, l int32
	var as, S, at, T, U, au, av, h, i, u, V, n, v, W, X, aw int32
	var w, Y, ax, Z, ay, o, az, aa, aA, ab, ac, aB, aC, d, aD, aE int32
	x = 0
	ad = m.G0
	e = ad - 16
	m.G0 = e
	y = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(z-3) <= 4294967293 {
		goto h
	}
	p = l0 + 48
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if af == 6 {
		goto i
	}
	A = 1
	B = Fn9542(m, p, A)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if B != 0 {
		j = B
		goto e
	}
	F = p
	G = A
	H = 4
j:
	I = H
	J = F
	K = G
	L = 9
k:
	Fn9525(m, L, K, 0, I, J)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
f:
	m.G0 = e + 16
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c = Fn9485(m, f&-8+24)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	b = c + 16
	if f != 0 {
		goto l
	}
m:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(f+b))) = uint8(ao)
	if g == 1 {
		goto n
	}
	if g <= 0 {
		goto o
	}
	i = f
	u = g - 1
p:
	V = 0
	if i == V {
		goto q
	}
	n = b + i
	v = V
r:
	W = v + (n - 1)
	if uint32(W) < uint32(b) {
		goto s
	}
	X = v - 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aw == 47 {
		v = X
		goto r
	}
	w = X
t:
	Y = w + (n - 1)
	if uint32(Y) < uint32(b) {
		goto u
	}
	Z = w - 1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if ay != 47 {
		w = Z
		goto t
	}
	o = Z
v:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(o+n))))
	if az != 47 {
		goto w
	}
	aa = o - 1
	if uint32(b) <= uint32(n+aa) {
		o = aa
		goto v
	}
	aA = 47
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aA)
	d = 1
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	if uint32(i) <= uint32(d) {
		goto g
	}
	if u != 0 {
		i = d
		u = u - 1
		goto p
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto f
x:
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = am
	goto d
h:
	Fn9524(m, 1, 2)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		I = 0
		J = x
		K = x
		L = y
		goto k
	}
a:
	return
e:
	C = 1
	if z == C {
		g = C
		goto d
	}
	q = l0 - -64
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ai == 4 {
		goto y
	}
	E = 2
	aj = Fn9548(m, q, e+12, E)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto x
	}
	F = q
	G = E
	H = 0
	goto j
i:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	j = ag
	goto e
y:
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	g = D
	goto d
l:
	base.MemoryCopy(m, b, j+16, f)
	goto m
o:
	Fn9533(m, 2, 9205604, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto f
n:
	r = *(*int32)(unsafe.Add(a, uint32(j)+12))
	N = 0
	if r == N {
		goto z
	}
	k = b + r
	s = N
A:
	O = s + (k - 1)
	if uint32(O) < uint32(b) {
		goto B
	}
	P = s - 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ap == 47 {
		s = P
		goto A
	}
	t = P
C:
	Q = t + (k - 1)
	if uint32(Q) < uint32(b) {
		goto D
	}
	R = t - 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if ar != 47 {
		t = R
		goto C
	}
	l = R
E:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l+k))))
	if as != 47 {
		goto F
	}
	S = l - 1
	if uint32(b) <= uint32(k+S) {
		l = S
		goto E
	}
	at = 47
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(at)
	h = 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	goto g
z:
	h = 0
	goto c
B:
	av = 47
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(av)
	h = 1
	goto c
D:
	aq = 46
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aq)
	h = 1
	goto c
F:
	T = r + l
	U = 1
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(T+b+U))) = uint8(au)
	h = T + U
	goto c
q:
	d = 0
	goto b
s:
	aC = 47
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aC)
	d = 1
	goto b
u:
	ax = 46
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ax)
	d = 1
	goto b
w:
	ab = i + o
	ac = 1
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(ab+b+ac))) = uint8(aB)
	d = ab + ac
	goto b
}
func Fn7989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, x, d, g, e, h, y, o, i, z, A, p, B, f, q, r int32
	var s, j, k, c, b, C, t, D, E, F, l, u, G, v, w, H int32
	_ = z
	n = 0
	x = m.G0
	d = x - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == n {
		goto g
	}
	if 1431655766 <= uint32(l2) {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = e + l2*3
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) < uint32(y) {
		f = g
		q = e
		r = h
		s = e
		goto h
	}
	o = e
	i = h
i:
	z = Fn11736(m, l0, i, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(p)+12))
	f = p
	q = B
	r = i
	s = o
h:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	j = f + q + 16
	if l2 != 0 {
		goto j
	}
	v = j
	w = f
k:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = s - j + v
	m.G0 = d + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	Fn11865(m, 1, 9228203, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if 1431655765 < uint32(l2) {
		goto b
	}
	o = n
	i = l2 * 3
	goto i
c:
	return
j:
	k = l1
	c = j
l:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if l3 != 0 {
		goto d
	}
	if b != 32 {
		goto d
	}
	C = 43
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
m:
	l = c + 1
n:
	u = k + 1
	if uint32(u) < uint32(l1+l2) {
		k = u
		c = l
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = l
	w = G
	goto k
d:
	if uint32((b-58)&255) < 7 {
		goto a
	}
	if base.B2i32(uint32(b) < 48)&base.B2i32(uint32((b-47)&255) < 254) != 0 {
		goto a
	}
	if b != 95 {
		goto o
	}
e:
	t = b & 255
	if uint32(t) < 123 {
		goto f
	}
	if l3&base.B2i32(t == 126) != 0 {
		goto f
	}
a:
	D = 37
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b&15)+uint32(_consts[46]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>4))+uint32(_consts[46]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(F)
	l = c + 3
	goto n
f:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
	goto m
o:
	if uint32((b-91)&255) < 6 {
		goto a
	}
	goto e
	goto e
}
func Fn8120(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, j, k, l, g, f, n, b, o, p, c, q, d, e, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw int32
	_, _, _, _, _, _, _, _ = w, D, K, S, Z, ag, an, au
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = 8
	f = l - g
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn11536(m, f+g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = Fn11278(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(e)+20))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, d, 0, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(e)+28))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, d, 0, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto h
	}
i:
	F = *(*int32)(unsafe.Add(a, uint32(e)+36))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, d, 0, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto j
	}
k:
	N = *(*int32)(unsafe.Add(a, uint32(e)+44))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, d, 0, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto l
	}
m:
	U = *(*int32)(unsafe.Add(a, uint32(e)+52))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, d, 0, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto n
	}
o:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+60))
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, d, 0, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto p
	}
q:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+68))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, d, 0, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto r
	}
c:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+76))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, d, 0, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, _consts[47]))
	at = *(*int32)(unsafe.Add(a, uint32(as)+164))
	au = Fn11285(m, c, at, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
s:
	aw = m.G0
	m.G0 = aw + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9523(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto s
	}
a:
	return
f:
	u = *(*int32)(unsafe.Add(a, _consts[47]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+128))
	w = Fn11285(m, c, v, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto g
h:
	B = *(*int32)(unsafe.Add(a, _consts[47]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+144))
	D = Fn11285(m, c, C, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto i
j:
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+152))
	K = Fn11285(m, c, J, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto k
l:
	Q = *(*int32)(unsafe.Add(a, _consts[47]))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+132))
	S = Fn11285(m, c, R, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto m
n:
	X = *(*int32)(unsafe.Add(a, _consts[47]))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+136))
	Z = Fn11285(m, c, Y, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto o
p:
	ae = *(*int32)(unsafe.Add(a, _consts[47]))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+156))
	ag = Fn11285(m, c, af, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto q
r:
	al = *(*int32)(unsafe.Add(a, _consts[47]))
	am = *(*int32)(unsafe.Add(a, uint32(al)+160))
	an = Fn11285(m, c, am, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8398(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, w, b, x, y, z, j, d, A, k, l, n, o, B, C, D int32
	var E, F, e, G, H, g, I, J, K, L, N, O, P, p, h, Q int32
	var R, S, T, U, q, V, W, i, r, s, t, X, u, Y, f, Z int32
	var v, aa int32
	_, _, _, _, _ = G, I, K, N, P
	c = 0
	w = m.G0
	b = w - 4128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	y = Fn9560(m, x, 9287514, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == 0 {
		goto d
	}
	if j != 0 {
		goto d
	}
	Fn9538(m, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = b + 4128
	return
a:
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = k - 16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		goto f
	}
	u = 0
	Fn11869(m, u, 8764403, u)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
c:
	Fn12826(m, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = 0
	Fn8924(m, v, 2, 8515271, v)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	if d != 0 {
		goto g
	}
	q = 0
	V = Fn12770(m, n, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	i = q
	r = V
h:
	if r != 0 {
		goto i
	}
	s = k - 8
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		goto j
	}
e:
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
g:
	if l2 == 1 {
		goto k
	}
	E = Fn12842(m, d, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = E
l:
	if e == 0 {
		f = c
		goto c
	}
	G = 25695164
	H = *(*int32)(unsafe.Add(a, _consts[48]))
	g = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = g
	I = 25695152
	J = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = g
	K = 25695168
	L = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = g
	N = 25695172
	O = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = 0
	P = 25695160
	p = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = 1
	h = Fn12844(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn12843(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = H
	*(*int32)(unsafe.Add(a, _consts[49])) = J
	*(*int32)(unsafe.Add(a, _consts[50])) = L
	*(*int32)(unsafe.Add(a, _consts[51])) = O
	*(*int32)(unsafe.Add(a, _consts[52])) = p
	if p == 0 {
		goto m
	}
n:
	if h == 0 {
		f = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	T = Fn12770(m, S, h)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = h
	r = T
	goto h
k:
	o = Fn1154(m, d, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o == 0 {
		f = c
		goto c
	}
	C = Fn12841(m, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = C
	goto l
m:
	*(*int32)(unsafe.Add(a, _consts[53])) = 1
	goto n
i:
	f = i
	goto c
j:
	Fn12826(m, t)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn9009(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, c, q, r, s, t, u, b, h, g, v, w, x, y, z, A int32
	var B, i, j, k, C, D, E, F, G, H, I, l, J, e, K, n int32
	var L, d, o, N, O, P int32
	var f int64
	_, _, _, _ = w, A, E, G
	p = m.G0
	c = p - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, _consts[54]))
	if s == 0 {
		goto h
	}
	u = m.G0
	b = u - 48
	m.G0 = b
	h = -1
	g = *(*int32)(unsafe.Add(a, _consts[54]))
	if g == 0 {
		d = h
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if v&32 == 0 {
		d = h
		goto b
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4
	w = Fn8988(m, g, b+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if y == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if z == 0 {
		goto d
	}
	A = 25633856
	B = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = B - 1
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	k = *(*int32)(unsafe.Add(a, _consts[56]))
	if k&1048576 != 0 {
		goto i
	}
	if k&2 != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[57]))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, j, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	G = Fn11746(m, 25633856, 25633872)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if I&1 == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l == 0 {
		goto f
	}
	Fn9438(m, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
f:
	e = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if K&1 == e {
		d = e
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if n == 0 {
		d = e
		goto b
	}
	Fn9438(m, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = e
b:
	m.G0 = b + 48
	if d != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
c:
	m.G0 = c + 16
	return
g:
	Fn9523(m)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto c
	}
a:
	return
h:
	Fn8924(m, 8703817, 8, 8739109, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
i:
	Fn8986(m, j, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
j:
	o = *(*int32)(unsafe.Add(a, _consts[54]))
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	O = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 16
	Fn8924(m, 8703817, 8, 9241137, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn9088(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, r, c, s, g, t, u, v, w, d, x, h int32
	var y, z, A, B, C, D, i, E, F, j, e, G, f, H int32
	var k, I, l int64
	_ = F
	n = m.G0
	b = n - 80
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	p = Fn9560(m, o, 9100460, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != -1 {
		goto e
	}
f:
	m.G0 = b + 80
	return
a:
	return
e:
	r = *(*int32)(unsafe.Add(a, _consts[58]))
	if r != 0 {
		goto g
	}
h:
	B = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if B == 1 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[60])) = D
	I = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, _consts[61])) = I
	l = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, _consts[58])) = l
	if base.I32_wrap_i64(l) == 25637016 {
		goto j
	}
k:
	e = *(*int32)(unsafe.Add(a, _consts[59]))
	if e != 0 {
		goto l
	}
m:
	f = *(*int32)(unsafe.Add(a, _consts[60]))
	if f == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto f
g:
	c = *(*int32)(unsafe.Add(a, _consts[59]))
	if c == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	g = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u&-1008 != 0 {
		goto b
	}
	Fn11207(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	Fn9622(m, 25634660)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[60]))
	if d == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z&-1008 != 0 {
		goto c
	}
	Fn11207(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, _consts[60])) = 0
	k = 0
	*(*int64)(unsafe.Add(a, _consts[61])) = k
	*(*int64)(unsafe.Add(a, _consts[58])) = k
	goto h
n:
	Fn11591(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
o:
	Fn11591(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
i:
	Fn9622(m, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
j:
	i = Fn9469(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 25634660
	j = *(*int32)(unsafe.Add(a, _consts[58]))
	base.MemoryCopy(m, i, j, int32(156))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = i
	goto k
l:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
	goto m
}
func Fn9612(m *base.Module, l0 int32) {
	a := m.M
	var p, q, r, s, t, c, u, f, v, w, d, x, y, g, e, z int32
	var A, h, b, i, B, j, C, D, E, F, G, k, H, l, I, J int32
	var K, L, N, O, P, Q, R, S, n, T, U, V, o, W, X, Y int32
	var Z int32
	_ = K
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto h
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if r != 2 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	Fn11318(m, 25640828, 8534, c+12)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = 16
	m.G0 = c + f
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	w = m.G0
	d = w - f
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	x = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn11318(m, x, 7414, d+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.G0 = d + 16
	g = *(*int32)(unsafe.Add(a, _consts[63]))
	e = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if e == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	A = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = 24
	b = A + e*h - h
	i = e
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if B == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if C != 1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)+324))
	E = *(*int32)(unsafe.Add(a, uint32(D)+84))
	if E != z {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn11307(m, F, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	k = i - 1
	if k != 0 {
		b = b - 24
		i = k
		goto i
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if H == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l != 0 {
		goto j
	}
e:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if P != 2 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn11406(m, Q, 2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if S == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if n == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.T0[n].(func(*base.Module, int32))(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if V != 2 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == 0 {
		goto g
	}
	Fn9604(m, o, -1, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn11318(m, X, 7303, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
g:
	Z = m.G0
	m.G0 = Z + 32
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	K = m.T0[l].(func(*base.Module, int32, int32) int32)(m, I, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if N == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if O != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn9859(m *base.Module, l0 int32) {
	a := m.M
	var t, c, b, k, u, f, g, h, v, i, j, w, x, l, y, n int32
	var d, z, o, p, q, A, B, C, r, D, s, e, E int32
	t = m.G0
	c = t - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, _consts[65]))
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k&16785408 != 8192 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = *(*int32)(unsafe.Add(a, uint32(u-12)))
	if f&131072 != 0 {
		goto d
	}
	if f&33423359 == 0 {
		goto a
	}
	if f&16384 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i + 1
	j = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(i) < uint32(j) {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = j << 2
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l = Fn9486(m, x, j*112)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	n = l
f:
	d = n + i*28
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 124
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 4294967295
	z = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
a:
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(o)
	if l0 != 0 {
		goto g
	}
	p = o
h:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	if k&4096 != 0 {
		goto i
	}
	q = 62
j:
	A = Fn9860(m, 0, q, c+8, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = -1
k:
	m.G0 = c + 32
	return
c:
	e = s + g*28
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 201
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 4294967295
	E = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = E
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[66])) = h << 2
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	r = Fn9486(m, C, h*112)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	s = r
	goto c
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g + 1
	h = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(h) <= uint32(g) {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	s = v
	goto c
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	n = w
	goto f
b:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	p = 4
	goto h
i:
	q = 111
	goto j
}
func Fn10207(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, d, v, w, x, c, j, e, k, y, z, A, B, b, f, g int32
	var C, l, D, n, E, F, G, H, o, I, p, J, K, q, r, L int32
	var N, O, s, t, P, u, Q, R, h int32
	_, _ = J, N
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + i
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch v {
	case 0:
		goto g
	default:
		c = d
	case 10:
		goto h
	}
b:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + e
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if j != y {
		goto i
	}
	if uint32(j) < 4 {
		goto j
	}
	z = Fn11682(m, c, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = z
	f = B
c:
	g = l0 + f
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if C == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	n = D - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn11795(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	if G != 0 {
		goto k
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if o != 18 {
		goto l
	}
	if b != 0 {
		goto m
	}
	J = 25491588
	K = *(*int32)(unsafe.Add(a, _consts[68]))
	q = K - 1
	*(*int32)(unsafe.Add(a, _consts[68])) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if q == 0 {
		goto n
	}
o:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if L == 1 {
		u = r
		goto e
	}
	h = r
f:
	return h
h:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	c = x + 8
	goto b
g:
	Fn10097(m, i, l0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		c = 25636024
		goto b
	}
a:
	return 0
i:
	b = 0
	f = e
	goto c
j:
	b = 1
	f = e
	goto c
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	return H
e:
	Q = Fn10119(m, l0, u)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = Q
	goto f
p:
	if b == 0 {
		goto q
	}
	N = 25491588
	O = *(*int32)(unsafe.Add(a, _consts[68]))
	s = O - 1
	*(*int32)(unsafe.Add(a, _consts[68])) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if s == 0 {
		goto r
	}
s:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if P != 1 {
		h = t
		goto f
	}
	u = t
	goto e
l:
	if o == 34 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto t
	}
	p = 2
u:
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = p
	return l1 + 28
t:
	p = 3
	goto u
m:
	return l1 + 56
n:
	*(*int32)(unsafe.Add(a, _consts[68])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
q:
	return l1 + 56
r:
	*(*int32)(unsafe.Add(a, _consts[68])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto s
}
func Fn10211(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, i, w, j, x, y, z, A, d, b, e, B, k, C, l int32
	var D, E, F, f, G, n, H, o, I, J, K, L, p, N, q, O int32
	var P, r, s, Q, R, S, t, u, T, v, U, V, g int32
	_, _ = O, R
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + c
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if i != x {
		goto g
	}
	if uint32(i) < 4 {
		goto h
	}
	y = Fn11682(m, h, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = A
	b = y ^ 1
b:
	e = l0 + d
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if B == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	l = C - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11795(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if G == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	o = H - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11795(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	if K != 0 {
		goto i
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if p != 18 {
		goto j
	}
	if b != 0 {
		goto k
	}
	O = 25491588
	P = *(*int32)(unsafe.Add(a, _consts[68]))
	r = P - 1
	*(*int32)(unsafe.Add(a, _consts[68])) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if r == 0 {
		goto l
	}
m:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if Q == 1 {
		v = s
		goto e
	}
	g = s
f:
	return g
g:
	d = c
	b = 1
	goto b
h:
	d = c
	b = 0
	goto b
a:
	return 0
i:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	return L
e:
	U = Fn10119(m, l0, v)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = U
	goto f
n:
	if b == 0 {
		goto o
	}
	R = 25491588
	S = *(*int32)(unsafe.Add(a, _consts[68]))
	t = S - 1
	*(*int32)(unsafe.Add(a, _consts[68])) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if t == 0 {
		goto p
	}
q:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if T != 1 {
		g = u
		goto f
	}
	v = u
	goto e
j:
	if p == 34 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto r
	}
	q = 2
s:
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = q
	return l1 + 28
r:
	q = 3
	goto s
k:
	return l1 + 56
l:
	*(*int32)(unsafe.Add(a, _consts[68])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
o:
	return l1 + 56
p:
	*(*int32)(unsafe.Add(a, _consts[68])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto q
}
func Fn10213(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, d, v, w, x, c, j, e, k, y, z, A, B, b, f, g int32
	var C, l, D, n, E, F, G, H, o, I, p, J, K, q, r, L int32
	var N, O, s, t, P, u, Q, R, h int32
	_, _ = J, N
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + i
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch v {
	case 0:
		goto g
	default:
		c = d
	case 10:
		goto h
	}
b:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + e
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if j != y {
		goto i
	}
	if uint32(j) < 4 {
		goto j
	}
	z = Fn11682(m, c, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = z ^ 1
	f = B
c:
	g = l0 + f
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if C == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	n = D - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn11795(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	if G != 0 {
		goto k
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if o != 18 {
		goto l
	}
	if b != 0 {
		goto m
	}
	J = 25491588
	K = *(*int32)(unsafe.Add(a, _consts[68]))
	q = K - 1
	*(*int32)(unsafe.Add(a, _consts[68])) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if q == 0 {
		goto n
	}
o:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if L == 1 {
		u = r
		goto e
	}
	h = r
f:
	return h
h:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	c = x + 8
	goto b
g:
	Fn10097(m, i, l0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		c = 25636024
		goto b
	}
a:
	return 0
i:
	b = 1
	f = e
	goto c
j:
	b = 0
	f = e
	goto c
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	return H
e:
	Q = Fn10119(m, l0, u)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = Q
	goto f
p:
	if b == 0 {
		goto q
	}
	N = 25491588
	O = *(*int32)(unsafe.Add(a, _consts[68]))
	s = O - 1
	*(*int32)(unsafe.Add(a, _consts[68])) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if s == 0 {
		goto r
	}
s:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if P != 1 {
		h = t
		goto f
	}
	u = t
	goto e
l:
	if o == 34 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto t
	}
	p = 2
u:
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = p
	return l1 + 28
t:
	p = 3
	goto u
m:
	return l1 + 56
n:
	*(*int32)(unsafe.Add(a, _consts[68])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
q:
	return l1 + 56
r:
	*(*int32)(unsafe.Add(a, _consts[68])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto s
}
func Fn10218(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, C, b, p, q, D, E, F, r, G, H, d, e, I, J, g int32
	var K, s, h, i, j, t, u, v, k, w, l, L, N, f, O, x int32
	var P, y, Q, R, S, T, U, V, z, A, W, X, Y, B int32
	var Z, aa, ab, ac, n, o float64
	_ = U
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + C
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 4 {
		goto j
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q != 4 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if E != F {
		goto c
	}
f:
	return l1 + 56
g:
	return B
c:
	U = 25491588
	V = *(*int32)(unsafe.Add(a, _consts[68]))
	z = V - 1
	*(*int32)(unsafe.Add(a, _consts[68])) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if z == 0 {
		goto l
	}
m:
	W = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if W != 1 {
		B = A
		goto g
	}
	X = Fn10119(m, l0, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return X
b:
	S = Fn10216(m, l0, l1, b, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	B = S
	goto g
n:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if H != 6 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == e {
		f = 1
		goto d
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if I <= 57 {
		goto o
	}
p:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g != K {
		f = 0
		goto d
	}
	s = 16
	h = 0
	if g == h {
		l = h
		goto h
	}
	i = d + s
	j = e + s
	t = g
q:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == v {
		goto r
	}
	l = u - v
h:
	f = base.B2i32(l == 0)
d:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if O == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	y = P - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
i:
	if f != 0 {
		goto f
	}
	goto c
e:
	if base.F64_eq(o, n) != 0 {
		goto f
	}
	goto c
s:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r != 5 {
		goto t
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)))
	ac = *(*float64)(unsafe.Add(a, uint32(c)))
	n = ab
	o = ac
	goto e
j:
	switch p - 5 {
	case 0:
		goto s
	case 1:
		goto n
	default:
		goto b
	}
k:
	if q != 5 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(D)
	o = Z
	goto e
t:
	if r != 4 {
		goto b
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	n = aa
	o = base.F64_convert_i32_s(G)
	goto e
u:
	L = Fn11707(m, d, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = L
	goto d
o:
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if J < 58 {
		goto u
	}
	goto p
r:
	k = 1
	w = t - k
	if w != 0 {
		i = i + k
		j = j + k
		t = w
		goto q
	}
	l = h
	goto h
a:
	return 0
l:
	*(*int32)(unsafe.Add(a, _consts[68])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
}
func Fn10220(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, C, c, p, q, D, E, F, r, G, H, d, e, I, J int32
	var g, K, s, h, i, j, t, u, v, k, w, l, L, N, f, O int32
	var x, P, y, Q, R, S, z, T, A, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, n, o float64
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + C
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p != 4 {
		goto j
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 4 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if E != F {
		goto c
	}
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = 3
	return l1 + 28
a:
	X = Fn10216(m, l0, l1, c, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	return X
c:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = 2
	return l1 + 28
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if H != 6 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		f = 1
		goto d
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if I <= 57 {
		goto m
	}
n:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g != K {
		f = 0
		goto d
	}
	s = 16
	h = 0
	if g == h {
		l = h
		goto g
	}
	i = d + s
	j = e + s
	t = g
o:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == v {
		goto p
	}
	l = u - v
g:
	f = base.B2i32(l == 0)
d:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if O == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	y = P - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn9438(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
h:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if S == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	A = T - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
i:
	if f != 0 {
		goto f
	}
	goto c
e:
	if base.F64_eq(o, n) != 0 {
		goto f
	}
	goto c
q:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 5 {
		goto r
	}
	ac = *(*float64)(unsafe.Add(a, uint32(c)))
	ad = *(*float64)(unsafe.Add(a, uint32(b)))
	n = ac
	o = ad
	goto e
j:
	switch p - 5 {
	case 0:
		goto q
	case 1:
		goto l
	default:
		goto a
	}
k:
	if q != 5 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*float64)(unsafe.Add(a, uint32(b)))
	n = base.F64_convert_i32_s(D)
	o = aa
	goto e
r:
	if r != 4 {
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	n = ab
	o = base.F64_convert_i32_s(G)
	goto e
s:
	L = Fn11707(m, d, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	f = L
	goto d
m:
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if J < 58 {
		goto s
	}
	goto n
p:
	k = 1
	w = t - k
	if w != 0 {
		i = i + k
		j = j + k
		t = w
		goto o
	}
	l = h
	goto g
b:
	return 0
}
func Fn10227(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, D, c, p, q, E, F, G, r, H, I, d, e, J, K int32
	var g, L, s, h, i, j, t, u, v, k, w, l, N, O, f, P int32
	var x, Q, y, R, S, T, U, V, W, z, A, X, Y, Z, B int32
	var aa, ab, ac, ad, n, o float64
	_ = V
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + D
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p != 4 {
		goto j
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 4 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if F != G {
		goto c
	}
f:
	return l1 + 56
g:
	return B
c:
	V = 25491588
	W = *(*int32)(unsafe.Add(a, _consts[68]))
	z = W - 1
	*(*int32)(unsafe.Add(a, _consts[68])) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if z == 0 {
		goto l
	}
m:
	X = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if X != 1 {
		B = A
		goto g
	}
	Y = Fn10119(m, l0, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return Y
b:
	T = Fn10216(m, l0, l1, c, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	B = T
	goto g
n:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if I != 6 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		f = 1
		goto d
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if J <= 57 {
		goto o
	}
p:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g != L {
		f = 0
		goto d
	}
	s = 16
	h = 0
	if g == h {
		l = h
		goto h
	}
	i = d + s
	j = e + s
	t = g
q:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == v {
		goto r
	}
	l = u - v
h:
	f = base.B2i32(l == 0)
d:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if P == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	y = Q - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
i:
	if f != 0 {
		goto f
	}
	goto c
e:
	if base.F64_eq(o, n) != 0 {
		goto f
	}
	goto c
s:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 5 {
		goto t
	}
	ac = *(*float64)(unsafe.Add(a, uint32(c)))
	ad = *(*float64)(unsafe.Add(a, uint32(b)))
	n = ac
	o = ad
	goto e
j:
	switch p - 5 {
	case 0:
		goto s
	case 1:
		goto n
	default:
		goto b
	}
k:
	if q != 5 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*float64)(unsafe.Add(a, uint32(b)))
	n = base.F64_convert_i32_s(E)
	o = aa
	goto e
t:
	if r != 4 {
		goto b
	}
	ab = *(*float64)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	n = ab
	o = base.F64_convert_i32_s(H)
	goto e
u:
	N = Fn11707(m, d, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = N
	goto d
o:
	K = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if K < 58 {
		goto u
	}
	goto p
r:
	k = 1
	w = t - k
	if w != 0 {
		i = i + k
		j = j + k
		t = w
		goto q
	}
	l = h
	goto h
a:
	return 0
l:
	*(*int32)(unsafe.Add(a, _consts[68])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
}
func Fn10228(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, D, c, p, q, E, F, G, r, H, I, d, e, J, K int32
	var g, L, s, h, i, j, t, u, v, k, w, l, N, O, f, P int32
	var x, Q, y, R, S, T, U, V, W, z, A, X, Y, Z, B int32
	var aa, ab, ac, ad, n, o float64
	_ = V
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + D
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p != 4 {
		goto j
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 4 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if F != G {
		goto c
	}
f:
	V = 25491588
	W = *(*int32)(unsafe.Add(a, _consts[68]))
	z = W - 1
	*(*int32)(unsafe.Add(a, _consts[68])) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if z == 0 {
		goto l
	}
m:
	X = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if X != 1 {
		B = A
		goto g
	}
	Y = Fn10119(m, l0, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return Y
g:
	return B
b:
	T = Fn10216(m, l0, l1, c, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	B = T
	goto g
c:
	return l1 + 56
n:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if I != 6 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		f = 1
		goto d
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if J <= 57 {
		goto o
	}
p:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g != L {
		f = 0
		goto d
	}
	s = 16
	h = 0
	if g == h {
		l = h
		goto h
	}
	i = d + s
	j = e + s
	t = g
q:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == v {
		goto r
	}
	l = u - v
h:
	f = base.B2i32(l == 0)
d:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if P == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	y = Q - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
i:
	if f != 0 {
		goto f
	}
	goto c
e:
	if base.F64_eq(o, n) != 0 {
		goto f
	}
	goto c
s:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 5 {
		goto t
	}
	ac = *(*float64)(unsafe.Add(a, uint32(c)))
	ad = *(*float64)(unsafe.Add(a, uint32(b)))
	n = ac
	o = ad
	goto e
j:
	switch p - 5 {
	case 0:
		goto s
	case 1:
		goto n
	default:
		goto b
	}
k:
	if q != 5 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*float64)(unsafe.Add(a, uint32(b)))
	n = base.F64_convert_i32_s(E)
	o = aa
	goto e
t:
	if r != 4 {
		goto b
	}
	ab = *(*float64)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	n = ab
	o = base.F64_convert_i32_s(H)
	goto e
u:
	N = Fn11707(m, d, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = N
	goto d
o:
	K = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if K < 58 {
		goto u
	}
	goto p
r:
	k = 1
	w = t - k
	if w != 0 {
		i = i + k
		j = j + k
		t = w
		goto q
	}
	l = h
	goto h
a:
	return 0
l:
	*(*int32)(unsafe.Add(a, _consts[68])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
}
func Fn10235(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, C, b, p, q, D, E, F, r, G, H, d, e, I, J, g int32
	var K, s, h, i, j, t, u, v, k, w, l, L, N, f, O, x int32
	var P, y, Q, R, S, T, U, V, z, A, W, X, Y, B int32
	var Z, aa, ab, ac, n, o float64
	_ = U
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + C
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 4 {
		goto j
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q != 4 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if E == F {
		goto c
	}
f:
	return l1 + 56
g:
	return B
c:
	U = 25491588
	V = *(*int32)(unsafe.Add(a, _consts[68]))
	z = V - 1
	*(*int32)(unsafe.Add(a, _consts[68])) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if z == 0 {
		goto l
	}
m:
	W = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if W != 1 {
		B = A
		goto g
	}
	X = Fn10119(m, l0, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return X
b:
	S = Fn10233(m, l0, l1, b, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	B = S
	goto g
n:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if H != 6 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == e {
		f = 1
		goto d
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if I <= 57 {
		goto o
	}
p:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g != K {
		f = 0
		goto d
	}
	s = 16
	h = 0
	if g == h {
		l = h
		goto h
	}
	i = d + s
	j = e + s
	t = g
q:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == v {
		goto r
	}
	l = u - v
h:
	f = base.B2i32(l == 0)
d:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if O == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	y = P - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
i:
	if f == 0 {
		goto f
	}
	goto c
e:
	if base.F64_ne(o, n) != 0 {
		goto f
	}
	goto c
s:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r != 5 {
		goto t
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)))
	ac = *(*float64)(unsafe.Add(a, uint32(c)))
	n = ab
	o = ac
	goto e
j:
	switch p - 5 {
	case 0:
		goto s
	case 1:
		goto n
	default:
		goto b
	}
k:
	if q != 5 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(D)
	o = Z
	goto e
t:
	if r != 4 {
		goto b
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	n = aa
	o = base.F64_convert_i32_s(G)
	goto e
u:
	L = Fn11707(m, d, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = L
	goto d
o:
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if J < 58 {
		goto u
	}
	goto p
r:
	k = 1
	w = t - k
	if w != 0 {
		i = i + k
		j = j + k
		t = w
		goto q
	}
	l = h
	goto h
a:
	return 0
l:
	*(*int32)(unsafe.Add(a, _consts[68])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
}
func Fn10236(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, C, b, p, q, D, E, F, r, G, H, d, e, I, J, g int32
	var K, s, h, i, j, t, u, v, k, w, l, L, N, f, O, x int32
	var P, y, Q, R, S, T, U, V, z, A, W, X, Y, B int32
	var Z, aa, ab, ac, n, o float64
	_ = U
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + C
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 4 {
		goto j
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q != 4 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if E == F {
		goto c
	}
f:
	U = 25491588
	V = *(*int32)(unsafe.Add(a, _consts[68]))
	z = V - 1
	*(*int32)(unsafe.Add(a, _consts[68])) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if z == 0 {
		goto l
	}
m:
	W = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if W != 1 {
		B = A
		goto g
	}
	X = Fn10119(m, l0, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return X
g:
	return B
b:
	S = Fn10233(m, l0, l1, b, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	B = S
	goto g
c:
	return l1 + 56
n:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if H != 6 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == e {
		f = 1
		goto d
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if I <= 57 {
		goto o
	}
p:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g != K {
		f = 0
		goto d
	}
	s = 16
	h = 0
	if g == h {
		l = h
		goto h
	}
	i = d + s
	j = e + s
	t = g
q:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == v {
		goto r
	}
	l = u - v
h:
	f = base.B2i32(l == 0)
d:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if O == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	y = P - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
i:
	if f == 0 {
		goto f
	}
	goto c
e:
	if base.F64_ne(o, n) != 0 {
		goto f
	}
	goto c
s:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r != 5 {
		goto t
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)))
	ac = *(*float64)(unsafe.Add(a, uint32(c)))
	n = ab
	o = ac
	goto e
j:
	switch p - 5 {
	case 0:
		goto s
	case 1:
		goto n
	default:
		goto b
	}
k:
	if q != 5 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(D)
	o = Z
	goto e
t:
	if r != 4 {
		goto b
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	n = aa
	o = base.F64_convert_i32_s(G)
	goto e
u:
	L = Fn11707(m, d, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = L
	goto d
o:
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if J < 58 {
		goto u
	}
	goto p
r:
	k = 1
	w = t - k
	if w != 0 {
		i = i + k
		j = j + k
		t = w
		goto q
	}
	l = h
	goto h
a:
	return 0
l:
	*(*int32)(unsafe.Add(a, _consts[68])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
}
func Fn10237(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, C, c, p, q, D, E, F, r, G, H, d, e, I, J int32
	var g, K, s, h, i, j, t, u, v, k, w, l, L, N, f, O int32
	var x, P, y, Q, R, S, z, T, A, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, n, o float64
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + C
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p != 4 {
		goto j
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 4 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if E == F {
		goto c
	}
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = 3
	return l1 + 28
a:
	X = Fn10233(m, l0, l1, c, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	return X
c:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = 2
	return l1 + 28
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if H != 6 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		f = 1
		goto d
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if I <= 57 {
		goto m
	}
n:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g != K {
		f = 0
		goto d
	}
	s = 16
	h = 0
	if g == h {
		l = h
		goto g
	}
	i = d + s
	j = e + s
	t = g
o:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == v {
		goto p
	}
	l = u - v
g:
	f = base.B2i32(l == 0)
d:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if O == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	y = P - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn9438(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
h:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if S == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	A = T - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
i:
	if f == 0 {
		goto f
	}
	goto c
e:
	if base.F64_ne(o, n) != 0 {
		goto f
	}
	goto c
q:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 5 {
		goto r
	}
	ac = *(*float64)(unsafe.Add(a, uint32(c)))
	ad = *(*float64)(unsafe.Add(a, uint32(b)))
	n = ac
	o = ad
	goto e
j:
	switch p - 5 {
	case 0:
		goto q
	case 1:
		goto l
	default:
		goto a
	}
k:
	if q != 5 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*float64)(unsafe.Add(a, uint32(b)))
	n = base.F64_convert_i32_s(D)
	o = aa
	goto e
r:
	if r != 4 {
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	n = ab
	o = base.F64_convert_i32_s(G)
	goto e
s:
	L = Fn11707(m, d, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	f = L
	goto d
m:
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if J < 58 {
		goto s
	}
	goto n
p:
	k = 1
	w = t - k
	if w != 0 {
		i = i + k
		j = j + k
		t = w
		goto o
	}
	l = h
	goto g
b:
	return 0
}
func Fn10244(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, D, c, p, q, E, F, G, r, H, I, d, e, J, K int32
	var g, L, s, h, i, j, t, u, v, k, w, l, N, O, f, P int32
	var x, Q, y, R, S, T, U, V, W, z, A, X, Y, Z, B int32
	var aa, ab, ac, ad, n, o float64
	_ = V
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + D
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p != 4 {
		goto j
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 4 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if F == G {
		goto c
	}
f:
	return l1 + 56
g:
	return B
c:
	V = 25491588
	W = *(*int32)(unsafe.Add(a, _consts[68]))
	z = W - 1
	*(*int32)(unsafe.Add(a, _consts[68])) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if z == 0 {
		goto l
	}
m:
	X = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if X != 1 {
		B = A
		goto g
	}
	Y = Fn10119(m, l0, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return Y
b:
	T = Fn10233(m, l0, l1, c, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	B = T
	goto g
n:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if I != 6 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		f = 1
		goto d
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if J <= 57 {
		goto o
	}
p:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g != L {
		f = 0
		goto d
	}
	s = 16
	h = 0
	if g == h {
		l = h
		goto h
	}
	i = d + s
	j = e + s
	t = g
q:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == v {
		goto r
	}
	l = u - v
h:
	f = base.B2i32(l == 0)
d:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if P == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	y = Q - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
i:
	if f == 0 {
		goto f
	}
	goto c
e:
	if base.F64_ne(o, n) != 0 {
		goto f
	}
	goto c
s:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 5 {
		goto t
	}
	ac = *(*float64)(unsafe.Add(a, uint32(c)))
	ad = *(*float64)(unsafe.Add(a, uint32(b)))
	n = ac
	o = ad
	goto e
j:
	switch p - 5 {
	case 0:
		goto s
	case 1:
		goto n
	default:
		goto b
	}
k:
	if q != 5 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*float64)(unsafe.Add(a, uint32(b)))
	n = base.F64_convert_i32_s(E)
	o = aa
	goto e
t:
	if r != 4 {
		goto b
	}
	ab = *(*float64)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	n = ab
	o = base.F64_convert_i32_s(H)
	goto e
u:
	N = Fn11707(m, d, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = N
	goto d
o:
	K = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if K < 58 {
		goto u
	}
	goto p
r:
	k = 1
	w = t - k
	if w != 0 {
		i = i + k
		j = j + k
		t = w
		goto q
	}
	l = h
	goto h
a:
	return 0
l:
	*(*int32)(unsafe.Add(a, _consts[68])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
}
func Fn10245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, D, c, p, q, E, F, G, r, H, I, d, e, J, K int32
	var g, L, s, h, i, j, t, u, v, k, w, l, N, O, f, P int32
	var x, Q, y, R, S, T, U, V, W, z, A, X, Y, Z, B int32
	var aa, ab, ac, ad, n, o float64
	_ = V
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + D
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p != 4 {
		goto j
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 4 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if F == G {
		goto c
	}
f:
	V = 25491588
	W = *(*int32)(unsafe.Add(a, _consts[68]))
	z = W - 1
	*(*int32)(unsafe.Add(a, _consts[68])) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if z == 0 {
		goto l
	}
m:
	X = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if X != 1 {
		B = A
		goto g
	}
	Y = Fn10119(m, l0, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return Y
g:
	return B
b:
	T = Fn10233(m, l0, l1, c, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	B = T
	goto g
c:
	return l1 + 56
n:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if I != 6 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		f = 1
		goto d
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if J <= 57 {
		goto o
	}
p:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g != L {
		f = 0
		goto d
	}
	s = 16
	h = 0
	if g == h {
		l = h
		goto h
	}
	i = d + s
	j = e + s
	t = g
q:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == v {
		goto r
	}
	l = u - v
h:
	f = base.B2i32(l == 0)
d:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if P == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	y = Q - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
i:
	if f == 0 {
		goto f
	}
	goto c
e:
	if base.F64_ne(o, n) != 0 {
		goto f
	}
	goto c
s:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 5 {
		goto t
	}
	ac = *(*float64)(unsafe.Add(a, uint32(c)))
	ad = *(*float64)(unsafe.Add(a, uint32(b)))
	n = ac
	o = ad
	goto e
j:
	switch p - 5 {
	case 0:
		goto s
	case 1:
		goto n
	default:
		goto b
	}
k:
	if q != 5 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*float64)(unsafe.Add(a, uint32(b)))
	n = base.F64_convert_i32_s(E)
	o = aa
	goto e
t:
	if r != 4 {
		goto b
	}
	ab = *(*float64)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	n = ab
	o = base.F64_convert_i32_s(H)
	goto e
u:
	N = Fn11707(m, d, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = N
	goto d
o:
	K = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if K < 58 {
		goto u
	}
	goto p
r:
	k = 1
	w = t - k
	if w != 0 {
		i = i + k
		j = j + k
		t = w
		goto q
	}
	l = h
	goto h
a:
	return 0
l:
	*(*int32)(unsafe.Add(a, _consts[68])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
}
func Fn10272(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, d, x, h, y, z, b, g, p, A, B, i, C, D, E, F int32
	var G, q, H, j, I, c, k, J, r, K, f, l, L, N, n, s int32
	var O, e, P, t, Q, R, S, T, o, U, u, V, v, W, X, Y int32
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if y == 12 {
		goto f
	}
	b = h
g:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if A == p {
		c = b
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if B == 10 {
		goto h
	}
	j = b
i:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	c = j
c:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if r&65280 == 0 {
		f = c
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = K + 1
	f = c
d:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + N
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if s&65280 != 0 {
		goto j
	}
k:
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	t = P - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if R&-1008 != 0 {
		goto a
	}
	Fn11207(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
a:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if U == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	v = V - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11795(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
e:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	return Y + 28
f:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	b = z
	goto g
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if C != 0 {
		goto m
	}
	q = i + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if H == 0 {
		c = q
		goto c
	}
	j = q
	goto i
m:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	F = Fn10099(m, b, g, 1, int32(uint32(E)>>31), d+12)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		f = F
		goto d
	}
b:
	return 0
j:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = O + 1
	goto k
l:
	Fn11795(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10329(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, j, k, B, C, d, l, D, f, E, F, g, G, H, I int32
	var b, n, J, K, o, L, N, c, O, P, Q, p, R, S, q, r int32
	var s, T, h, t, U, e, V, u, v, w, W, i, X, x, Y, y int32
	var Z, aa, ab, ac int32
	var ad int64
	z = m.G0
	m.G0 = z - 32
	A = m.G0
	if A < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + j
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if B == 0 {
		goto h
	}
	d = k
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if E == 6 {
		goto j
	}
	g = Fn11641(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if g != 0 {
		b = g
		n = g
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if H&6 == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = 0
	w = I
k:
	*(*int32)(unsafe.Add(a, uint32(l0+w)+8)) = v
b:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if X == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	y = Y - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11795(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = m.G0
	m.G0 = ac + 32
	return ab + 56
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10097(m, j, l0)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		d = 25636024
		goto i
	}
a:
	return 0
d:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if J == 10 {
		goto l
	}
	o = d
m:
	L = *(*int32)(unsafe.Add(a, uint32(l)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	c = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, n, o, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if P&64 != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	p = Q - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if S == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q&65280 == 0 {
		e = c
		goto f
	}
	if q&255 == 10 {
		goto n
	}
	h = c
o:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = U + 1
	e = h
f:
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0+u))) = ad
	v = V
	w = u
	goto k
j:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	b = 0
	n = F
	goto d
l:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	o = K + 8
	goto m
n:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = r + 8
	T = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if T == 0 {
		e = s
		goto f
	}
	h = s
	goto o
}
func Fn10448(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, t, b, u, f, g, l, v, n, w, x, y, h, z, A, B int32
	var i, o, C, p, D, E, e, F, G, q, H, I, J, j, d, K int32
	var L, N, r, O, P, s, Q, c int32
	var R, S, T, U int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = k + t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = u - 1
	g = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(l) <= uint32(f) {
		goto d
	}
	n = f
e:
	w = *(*int32)(unsafe.Add(a, uint32(g)+28))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+n*20)+11)))
	if x&6 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + y
	R = *(*int64)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if A == 10 {
		c = l1
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(B)+12))
	o = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(o) <= uint32(f) {
		goto f
	}
	p = f
g:
	D = *(*int32)(unsafe.Add(a, uint32(i)+28))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+p*20)+11)))
	if E&4 != 0 {
		c = l1
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = Fn9460(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149697
	S = *(*int64)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn11863(m, 8, 8870537, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = I
a:
	return c + 28
c:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + J
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if K == 10 {
		goto i
	}
	U = *(*int64)(unsafe.Add(a, uint32(j)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	c = l1
	goto a
d:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if v&64 == 0 {
		goto c
	}
	n = l
	goto e
f:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if C&64 == 0 {
		goto h
	}
	p = o
	goto g
b:
	return 0
i:
	T = *(*int64)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	r = N - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r == 0 {
		goto j
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if P == 0 {
		c = l1
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = Q + 1
	c = l1
	goto a
j:
	Fn9481(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	c = l1
	goto a
}
func Fn10528(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, e, v, f, h, w, k, x, c, l, n, y, g, z, A, B int32
	var i, C, o, D, p, E, F, d, G, q, H, I, j, J, r, K int32
	var b, L, N, O, P, Q, R, s, S, t, T, U, V int32
	var W, X int64
	u = m.G0
	e = u - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + v
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if w&1 != 0 {
		goto d
	}
	if h&255 != 10 {
		b = f
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	q = G - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q == 0 {
		goto e
	}
	j = d + 8
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if J == 0 {
		b = j
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = K + 1
	b = j
a:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	O = Fn11300(m, N, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != 0 {
		goto c
	}
	Fn10086(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if R == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	t = S - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	return V + 28
d:
	if h&255 == 12 {
		goto f
	}
	c = f
	l = h
g:
	if l&255 == 10 {
		goto h
	}
	g = Fn9460(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 111669149698
	W = *(*int64)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = g
i:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if C == 0 {
		b = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	p = D - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		b = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11795(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	b = c
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	c = k
	l = x
	goto g
h:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	goto i
b:
	return 0
e:
	X = *(*int64)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(e))) = X
	Fn9481(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	b = e
	goto a
}
func Fn10717(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, s, c, t, u, f, h, v, w, n, x, d, i, b, y, z int32
	var j, A, B, C, e, D, E, g, F, G, H, I, J, o, K, L int32
	var p, N, O, k, P, q, Q, r, R, S, T int32
	var U int64
	l = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = l0 + t
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if v == 6 {
		goto e
	}
	n = Fn11646(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = n
	i = n
f:
	b = l0 + u
	y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+36))
	j = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, i, 5, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch J {
	case 0:
		goto h
	default:
		o = j
	case 15:
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = o
b:
	if d == 0 {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if K&64 != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	p = L - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto c
	}
	Fn9438(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if P == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	r = Q - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11795(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return T + 28
e:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	d = l
	i = w
	goto f
a:
	return 0
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	e = m.T0[C].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, i, 5, c, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b == e {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	if I == 0 {
		o = e
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto b
k:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if E != 10 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F != 1 {
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(g)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(e))) = U
	Fn9481(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto b
}
func Fn10860(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, t, b, u, e, l, n, v, w, d, o, p, x, q, g, y int32
	var z, A, B, h, C, D, E, c, i, F, G, f, H, I, J, K int32
	var j, L, N, r, O, P, Q, R, s, S, T int32
	k = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + u
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + l
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if v == k {
		goto e
	}
	d = n
f:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if o != 8 {
		goto g
	}
	q = e
h:
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if y != 6 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	c = 0
	i = z
j:
	F = *(*int32)(unsafe.Add(a, uint32(g)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+36))
	f = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, i, 2, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if f != 0 {
		goto k
	}
	Fn10852(m, g, i, b, l1, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	if c == 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Q&64 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	s = R - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 16
	return T + 28
e:
	Fn10097(m, l, l0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		d = 25636024
		goto f
	}
a:
	return 0
i:
	h = Fn11641(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h != 0 {
		c = h
		i = h
		goto j
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if D&6 == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = 0
	goto b
d:
	Fn10314(m, e, d, l1, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
l:
	Fn10091(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
g:
	switch o {
	case 0:
		goto l
	default:
		goto d
	case 10:
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if x != 8 {
		goto d
	}
	q = p + 8
	goto h
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if I == 15 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if N&33554431 != 0 {
		goto o
	}
	r = 0
p:
	Fn10426(m, f, r, l1, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
m:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if J == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+K)+8)) = 1
	goto c
n:
	Fn10426(m, f, 0, l1, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
o:
	r = j
	goto p
}
func Fn10862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, t, c, u, v, w, i, x, y, z, A, j, k int32
	var l, B, f, n, C, d, g, o, D, h, e, E, F, G, H, I int32
	var J, K, L, N, p, O, P, Q, R, S int32
	_ = K
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	c = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, 0, l2, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	if v != 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j&65280 == 0 {
		d = c
		goto c
	}
	if j&255 == 10 {
		goto g
	}
	f = c
h:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = C + 1
	d = f
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	h = l4 + D
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if g&65280 != 0 {
		goto i
	}
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if F&1 == 0 {
		goto k
	}
	Fn11695(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
l:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+24))
	K = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, b, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = N - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	if p == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if P&-1008 != 0 {
		goto b
	}
	Fn11207(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	Fn11796(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if c != b+16 {
		goto d
	}
	Fn11796(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	m.G0 = b + 32
	return
a:
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = w - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if i == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if y&-1008 != 0 {
		goto e
	}
	Fn11207(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	A = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+A)+8)) = 0
	goto d
n:
	Fn11591(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = k + 8
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if B == 0 {
		d = l
		goto c
	}
	f = l
	goto h
i:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
	goto j
k:
	Fn11693(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto l
m:
	Fn11591(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10893(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, f, g, x, y, h, z, A, i, j, B, C, D, E, F int32
	var G, k, c, d, H, l, I, n, J, K, L, N, o, O, p, P int32
	var Q, q, r, R, S, T, s, t, U, u, V, W, e, b, X int32
	_, _ = P, S
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + f
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if x != 8 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = i & 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = *(*int32)(unsafe.Add(a, uint32(h)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+40))
	E = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, A, j, B+i&-2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = G
	c = E ^ j
h:
	d = l0 + k
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if H == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	n = I - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11795(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
c:
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	if L != 0 {
		goto i
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if o != 18 {
		goto j
	}
	if c != 0 {
		goto k
	}
	P = 25491588
	Q = *(*int32)(unsafe.Add(a, _consts[68]))
	q = Q - 1
	*(*int32)(unsafe.Add(a, _consts[68])) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if q == 0 {
		goto l
	}
m:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if R == 1 {
		u = r
		goto d
	}
	e = r
e:
	b = e
a:
	X = m.G0
	m.G0 = X + 32
	return b
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = f
	c = y & 1
	goto h
b:
	return 0
i:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = N
	goto a
d:
	V = Fn10119(m, l0, u)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	e = V
	goto e
n:
	if c == 0 {
		goto o
	}
	S = 25491588
	T = *(*int32)(unsafe.Add(a, _consts[68]))
	s = T - 1
	*(*int32)(unsafe.Add(a, _consts[68])) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if s == 0 {
		goto p
	}
q:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if U != 1 {
		e = t
		goto e
	}
	u = t
	goto d
j:
	if o == 34 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto r
	}
	p = 2
s:
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = p
	b = l1 + 28
	goto a
r:
	p = 3
	goto s
k:
	b = l1 + 56
	goto a
l:
	*(*int32)(unsafe.Add(a, _consts[68])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
o:
	b = l1 + 56
	goto a
p:
	*(*int32)(unsafe.Add(a, _consts[68])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto q
}
func Fn10925(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, s, t, u, v, w, x, y, z, c, i, A, j, d, k, B int32
	var l, e, C, D, f, g, E, n, F, G, h, H, o, I, p, J int32
	var K, L, q, N, O, P, r int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if s&2 != 0 {
		goto e
	}
	Fn11796(m, b+56)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn11796(m, b+72)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+5)))
	if y&16 != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	if l&65280 == 0 {
		goto b
	}
	e = k
g:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
b:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + D
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	if n&65280 != 0 {
		goto h
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if H == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	p = I - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11795(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if L != 4 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q <= N {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
d:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if O != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return 1
e:
	t = Fn10924(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		return t
	}
a:
	return 0
f:
	Fn11863(m, 8, 8870686, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if j&65280 != 0 {
		e = i
		goto g
	}
	goto b
h:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = F + 1
	goto i
j:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + P
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 1
	goto k
}
func Fn11268(m *base.Module, l0 int32) {
	a := m.M
	var B, j, C, g, D, E, F, G, H, h, i, I, d, k, b, c int32
	var l, n, J, o, p, K, q, r, L, N, s, t, u, v, w, e int32
	var f, x, y, O, z, A, P, Q int32
	var R, S, T, U, V int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = B<<4 | 8
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if D&128 != 0 {
		goto c
	}
	G = Fn9485(m, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = G
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -2
	*(*int64)(unsafe.Add(a, uint32(h))) = -1
	i = h + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I | 20
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto b
	}
	k = d & 3
	if uint32(d) < 4 {
		goto e
	}
	b = i
	c = g
	l = d & -4
f:
	R = *(*int64)(unsafe.Add(a, uint32(c)))
	n = 8
	J = *(*int32)(unsafe.Add(a, uint32(c+n)))
	*(*int32)(unsafe.Add(a, uint32(b+n))) = J
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	o = 24
	S = *(*int64)(unsafe.Add(a, uint32(c+o)))
	p = 32
	K = *(*int32)(unsafe.Add(a, uint32(c+p)))
	*(*int32)(unsafe.Add(a, uint32(b+o))) = K
	*(*int64)(unsafe.Add(a, uint32(b+16))) = S
	q = 48
	T = *(*int64)(unsafe.Add(a, uint32(c+q)))
	r = 56
	L = *(*int32)(unsafe.Add(a, uint32(c+r)))
	*(*int32)(unsafe.Add(a, uint32(b+40))) = L
	*(*int64)(unsafe.Add(a, uint32(b+p))) = T
	U = *(*int64)(unsafe.Add(a, uint32(c+72)))
	N = *(*int32)(unsafe.Add(a, uint32(c+80)))
	*(*int32)(unsafe.Add(a, uint32(b+r))) = N
	*(*int64)(unsafe.Add(a, uint32(b+q))) = U
	s = c + 96
	t = b - -64
	u = l - 4
	if u != 0 {
		b = t
		c = s
		l = u
		goto f
	}
	if k == 0 {
		goto b
	}
	v = t
	w = s
g:
	e = v
	f = w
	x = k
h:
	V = *(*int64)(unsafe.Add(a, uint32(f)))
	y = 8
	O = *(*int32)(unsafe.Add(a, uint32(f+y)))
	*(*int32)(unsafe.Add(a, uint32(e+y))) = O
	*(*int64)(unsafe.Add(a, uint32(e))) = V
	z = x - 1
	if z != 0 {
		e = e + 16
		f = f + 24
		x = z
		goto h
	}
b:
	A = g + C<<2
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if P&128 != 0 {
		goto i
	}
	Fn9438(m, A)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
c:
	E = Fn9436(m, j)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		h = E
		goto d
	}
a:
	return
e:
	v = i
	w = g
	goto g
i:
	Fn27978(m, A)
	a = m.M
	return
}
func Fn11294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, b, y, z, A, ae, af, ag, ah, ai, aj, ak, al, e, B, C int32
	var D, j, c, E, d, am, k, F, an, l, G, ao, n, H, ap, o int32
	var I, aq, p, J, ar, K, L, as, N, g, O, at, au, av, P, aw int32
	var Q, R, i, ax, q, ay, r, s, t, S, T, U, u, V, v, W int32
	var az, aA, aB, aC, w, X, aD, Y, Z, aE, aF, aa, aG, aH, aI, aJ int32
	var f, h, ab, aK, aL, aM, ac, aN, aO, aP, ad int32
	_, _ = au, aB
	x = 5381
	if 8 <= uint32(l2) {
		goto l
	}
	c = l1
	E = l2
	d = x
m:
	switch E - 1 {
	case 0:
		K = c
		L = d
		goto c
	case 1:
		p = c
		J = d
		goto d
	case 2:
		o = c
		I = d
		goto e
	case 3:
		n = c
		H = d
		goto f
	case 4:
		l = c
		G = d
		goto g
	case 5:
		k = c
		F = d
		goto h
	case 6:
		goto n
	default:
		N = d
	}
o:
	g = N | -2147483648
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if O&12 != 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(P+(aw|g)<<2)))
	if Q == -1 {
		goto i
	}
	R = Q
q:
	i = R + P
	ax = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ax != g {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if q == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ay != l2 {
		goto b
	}
	r = 0
	if l2 == r {
		v = r
		goto j
	}
	s = q + 16
	t = l1
	S = l2
r:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if T == U {
		goto s
	}
	v = T - U
j:
	if v == 0 {
		ad = i
		goto t
	}
b:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if W != -1 {
		R = W
		goto q
	}
i:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(az) < uint32(aA) {
		goto k
	}
	aB = Fn11287(m, l0, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	X = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + X
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aD + X
	Y = 24
	Z = l2&-8 + Y
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = aF & 128
	if aa != 0 {
		goto u
	}
	aI = Fn9485(m, Z)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	f = aI
v:
	h = w*Y + aE
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aa | 22
	ab = f + 16
	if l2 != 0 {
		goto w
	}
x:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+ab))) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aL & -17
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = (aM | g) << 2
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(ac+aN)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aP+ac))) = w * 24
	ad = h
t:
	return ad
l:
	b = l1
	y = l2
	z = x
y:
	A = 7
	ae = int32(*(*int8)(unsafe.Add(a, uint32(b+A))))
	af = int32(*(*int8)(unsafe.Add(a, uint32(b+6))))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(b+4))))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	e = 33
	B = ae + (af+(ag+(ah+(ai+(aj+(ak+(al+z*e)*e)*e)*e)*e)*e)*e)*e
	C = 8
	D = b + C
	j = y - C
	if uint32(A) < uint32(j) {
		b = D
		y = j
		z = B
		goto y
	}
	c = D
	E = j
	d = B
	goto m
c:
	as = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	N = as + L*33
	goto o
d:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	K = p + 1
	L = ar + J*33
	goto c
e:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	p = o + 1
	J = aq + I*33
	goto d
f:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = n + 1
	I = ap + H*33
	goto e
g:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	H = ao + G*33
	goto f
h:
	an = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = k + 1
	G = an + F*33
	goto g
n:
	am = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	k = c + 1
	F = am + d*33
	goto h
p:
	if O&8 != 0 {
		goto z
	}
	au = Fn11266(m, l0, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto i
z:
	Fn11264(m, l0)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		goto k
	}
a:
	return 0
s:
	u = 1
	V = S - u
	if V != 0 {
		s = s + u
		t = t + u
		S = V
		goto r
	}
	v = r
	goto j
u:
	aG = Fn9436(m, Z)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	f = aG
	goto v
w:
	base.MemoryCopy(m, ab, l1, l2)
	goto x
}
func Fn11704(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, j, b, k, l, o, z, d, A, p, n, q, h, B, C int32
	var i, r, s, e, f, D, E, t, F, G, u, H, I, v, J, K int32
	var w, x, L, y, N, O int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		goto b
	}
c:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if N&64 == 0 {
		goto d
	}
e:
	return l0
b:
	g = l0 + 16
	j = g + c
	b = 0
	k = c
f:
	l = g + b
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[70]))))
	if o != z {
		goto g
	}
	y = b + 1
	if uint32(g+y) < uint32(j) {
		b = y
		k = k + 3
		goto f
	}
	goto c
g:
	d = Fn9485(m, c&-8+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 22
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	p = d + 16
	if b != 0 {
		goto i
	}
j:
	if uint32(j) <= uint32(l) {
		goto a
	}
	n = d + b
	if (c-b)&3 != 0 {
		goto k
	}
	r = l
	s = n + 16
l:
	if 4294967292 < uint32(b-c) {
		goto a
	}
	e = s
	f = r
m:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(E)
	t = 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f+t))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(e+t))) = uint8(G)
	u = 2
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f+u))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(I)
	v = 3
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f+v))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(e+v))) = uint8(K)
	w = 4
	x = f + w
	if x != j {
		e = e + w
		f = x
		goto m
	}
a:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(c+p))) = uint8(L)
	return d
h:
	return 0
i:
	base.MemoryCopy(m, p, g, b)
	goto j
k:
	q = g + b
	h = 0
n:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h+q))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(h+n+16))) = uint8(C)
	i = h + 1
	if k&3 != i {
		h = i
		goto n
	}
	r = i + q
	s = i + n + 16
	goto l
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = O + 1
	goto e
}
func Fn11785(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, g, K, d, s, t, u, v, w, x, c, y, h, L, e, b int32
	var z, i, j, k, N, A, l, n, o, O, B, C, D, f, p, P int32
	var E, F, Q, q, G, H, I, J, R, S int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = l1 >> 5
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = g + K
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s <= d {
		goto b
	}
	c = r
c:
	if 7 < c {
		goto a
	}
	y = c << 2
	h = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[71])))
	if h == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[71]))) = L
	b = h
d:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	z = b + 20
	if 0 < g {
		goto e
	}
	j = z
f:
	k = l0 + 20
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = k + N<<2
	l = l1 & 31
	if l == 0 {
		goto g
	}
	D = 0
	f = k
	p = j
h:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(p))) = int32(int64(P<<(uint(l)%32)) | int64(D))
	E = 4
	F = p + E
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	q = int32(uint32(Q) >> (uint(32-l) % 32))
	G = f + E
	if uint32(G) < uint32(A) {
		D = q
		f = G
		p = F
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = q
	H = d + base.B2i32(q != 0)
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 8 <= I {
		goto j
	}
	J = I << 2
	R = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[71]))) = l0
	return b
b:
	t = r
	u = s
k:
	v = 1
	w = t + v
	x = u << (uint(v) % 32)
	if x <= d {
		t = w
		u = x
		goto k
	}
	c = w
	goto c
l:
	Fn11865(m, 1, 8397407, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	e = Fn27977(m, int32(int64(int32(4)<<(uint(c)%32))+int64(int32(20))))
	a = m.M
	if e == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = int32(1) << (uint(c) % 32)
	b = e
	goto d
e:
	i = g << 2
	if i != 0 {
		goto n
	}
o:
	j = i + b + 20
	goto f
n:
	base.MemoryFill(m, z, int32(0), i)
	goto o
g:
	n = k
	o = j
p:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	B = 4
	C = n + B
	if uint32(C) < uint32(A) {
		n = C
		o = o + B
		goto p
	}
	H = d
	goto i
j:
	Fn27978(m, l0)
	a = m.M
	return b
m:
	return 0
}
func Fn12330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, i, n, e, j, o, T, A, c, k, p, U, B, v, w, C int32
	var D, q, V, x, f, r, W, E, g, b, h, F, G, X, d, l int32
	var s, t, Y, Z, aa, H, ab, y, ac, I, ad, ae, J, af, K, ag int32
	var z, u, L, N, O, P, Q, R int32
	S = m.G0
	i = S - 16
	m.G0 = i
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(e) <= uint32(j) {
		c = e
		goto f
	}
	o = e
k:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch T - 10 {
	case 0, 3:
		goto l
	default:
		c = o
	}
f:
	if n <= 0 {
		goto g
	}
	if uint32(c) <= uint32(j) {
		goto g
	}
	k = c
	p = 0
m:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch U - 10 {
	case 0, 3:
		goto n
	default:
	}
	B = 1
	v = p + B
	w = k - B
	if base.B2i32(v < n)&base.B2i32(uint32(j) < uint32(w)) != 0 {
		k = w
		p = v
		goto m
	}
	D = c - v
	q = w
o:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch V - 10 {
	case 0, 3:
		goto p
	default:
		x = D
		f = q
	}
h:
	if uint32(e) <= uint32(f) {
		g = f
		goto b
	}
	r = f
q:
	W = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if -65 < W {
		g = r
		goto b
	}
	E = r + 1
	if E != e {
		r = E
		goto q
	}
	g = f + (e - x)
b:
	b = g
	h = 0
r:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if int32(1)<<(uint(F)%32)&9217 != 0 {
		goto s
	}
	G = 0
t:
	if G != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = X - b
	d = i + 12
	if b == 0 {
		goto i
	}
	if d == 0 {
		goto i
	}
	l = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	s = l & 255
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 <= l {
		goto u
	}
	if t < 2 {
		goto a
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if -65 < Y {
		goto a
	}
	if uint32(l) <= 4294967263 {
		goto v
	}
	if t == 2 {
		goto a
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -65 < aa {
		goto a
	}
	if uint32(l) <= 4294967279 {
		goto w
	}
	if uint32(t) < 4 {
		goto a
	}
	ad = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if -65 < ad {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 4
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	J = s<<18&1835008 | ae&63<<12
	if uint32(J-1114112) < 4293918720 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	K = 63
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	u = af&K | ag&K<<6 | J
d:
	if u < 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	N = L + h
	if n < N {
		goto c
	}
	b = b + L
	h = N
	goto r
x:
	c = j
	goto f
l:
	A = o - 1
	if uint32(j) < uint32(A) {
		o = A
		goto k
	}
	goto x
g:
	x = c
	f = c
	goto h
n:
	C = c - p
	if p == 0 {
		x = C
		f = k
		goto h
	}
	D = C
	q = k
	goto o
p:
	g = q + 1
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	O = e - g
	P = n - 1
	if h < P {
		goto z
	}
	Q = P
A:
	if O < h {
		goto B
	}
	R = Q
C:
	*(*int32)(unsafe.Add(a, uint32(l3))) = R
	m.G0 = i + 16
	return
c:
	goto y
s:
	G = base.B2i32(uint32(F) <= 13)
	goto t
e:
	u = z
	goto d
j:
	z = -1
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto j
i:
	if d == 0 {
		goto j
	}
	goto a
u:
	if t <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	u = s
	goto d
v:
	if uint32(l) < 4294967234 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	u = s<<6&1984 | Z&63
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	H = s << 12 & 61440
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	y = H | ab&63<<6
	if uint32(y) < 2048 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	I = y | ac&63
	if uint32(y) < 55296 {
		z = I
		goto e
	}
	if uint32(H) < 57344 {
		goto a
	}
	z = I
	goto e
z:
	Q = h
	goto A
B:
	R = O
	goto C
}
func Fn12511(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, q, E, F, j, r, d, b, k, e, G, y, l, z, s, t int32
	var n, H, o, I, A, u, f, g, v, B, C, J, K, h, i, p int32
	var D, c, L, w, N int32
	x = 0
	if l0 == x {
		goto h
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if q != 0 {
		goto i
	}
j:
	return
h:
	return
i:
	if q == 47 {
		goto k
	}
	j = l0
	r = q
l:
	if r&255 == 0 {
		c = j
		goto a
	}
	d = j
	b = j
	k = r
	e = x
c:
	switch k&255 - 46 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
d:
	u = e + 1
o:
	f = d
	g = b + 1
	v = k
p:
	B = v & 255
	if B != 0 {
		goto q
	}
	h = f
	i = g - 1
	p = u
b:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if D != 0 {
		d = h
		b = i
		k = D
		e = p
		goto c
	}
	c = h
a:
	if l1 == 0 {
		w = c
		goto e
	}
	if uint32(l0) < uint32(c) {
		w = c
		goto e
	}
	L = 46
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(L)
	w = c + 1
e:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(N)
	goto j
k:
	E = 47
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	j = l0 + 1
	r = F
	goto l
m:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch y - 46 {
	case 0:
		goto r
	case 1:
		A = 2
		goto f
	default:
	}
	if y == 0 {
		c = d
		goto a
	}
	goto d
n:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	b = b + 1
	k = G
	goto c
f:
	h = d
	i = b + A
	p = e
	goto b
r:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if l != 0 {
		goto s
	}
	z = 0
t:
	if z != 0 {
		goto d
	}
	if 0 < e {
		goto u
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if I != 47 {
		u = e
		goto o
	}
	if l == 0 {
		c = d
		goto a
	}
	A = 3
	goto f
s:
	z = base.B2i32(l != 47)
	goto t
u:
	s = d - 1
	if uint32(s) <= uint32(l0) {
		o = s
		goto g
	}
	t = s
v:
	n = t - 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if H == 47 {
		o = t
		goto g
	}
	if uint32(l0) < uint32(n) {
		t = n
		goto v
	}
	o = n
g:
	if l == 0 {
		c = o
		goto a
	}
	h = o
	i = b + 3
	p = e - 1
	goto b
w:
	K = 47
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(K)
	h = f + 1
	i = g
	p = u
	goto b
q:
	if B == 47 {
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(v)
	C = 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	f = f + C
	g = g + C
	v = J
	goto p
}
func Fn12637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, k, s, t, e, C, D, u, E, i, F, l, G, f, H int32
	var I, J, K, L, N, d, g, v, w, x, O, P, Q, n, R, y int32
	var S, z, j, h, A, o, p, T, q, r, c int32
	_ = F
	B = m.G0
	b = B - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	k = 1
	if l0 == 0 {
		c = k
		goto b
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	if l1 == s {
		c = k
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	e = Fn27923(m, b+11, 1, l1, t)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e <= 0 {
		goto f
	}
	i = 64000
	F = base.B2i32(uint32(e) < uint32(i))
	if uint32(e) < uint32(i) {
		goto g
	}
	l = i
h:
	G = *(*int32)(unsafe.Add(a, _consts[72]))
	f = m.T0[G].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if f == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = Fn27923(m, f, l, l1, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if 0 <= J {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, _consts[73]))
	m.T0[L].(func(*base.Module, int32))(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = k
b:
	m.G0 = b + 16
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	c = q
	goto b
d:
	h = z
k:
	A = int32(*(*int8)(unsafe.Add(a, uint32(h+j-1))))
	if 0 <= A {
		goto l
	}
	o = h - 1
	if uint32(h) < 2 {
		p = o
		goto e
	}
	if uint32(A) < 4294967232 {
		h = o
		goto k
	}
	p = o
e:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(p+j))) = uint8(T)
	q = 1
	r = j
	goto c
j:
	if uint32(e) < uint32(i) {
		q = 0
		r = f
		goto c
	}
	z = 63999
	j = f
	goto d
m:
	d = 32
	g = u
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	w = d - 1
	x = Fn27923(m, g, d, l1, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if base.B2i32(0 <= x)&base.B2i32(x < w) != 0 {
		q = 0
		r = g
		goto c
	}
	if 64000 <= d {
		z = w
		j = g
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[73]))
	m.T0[P].(func(*base.Module, int32))(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if 32000 < d {
		goto o
	}
	n = d << 1
p:
	R = *(*int32)(unsafe.Add(a, _consts[72]))
	y = m.T0[R].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if y != 0 {
		d = n
		g = y
		goto n
	}
	c = -1
	goto b
a:
	return 0
f:
	D = *(*int32)(unsafe.Add(a, _consts[72]))
	u = m.T0[D].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if u != 0 {
		goto m
	}
	c = -1
	goto b
g:
	l = e + 1
	goto h
i:
	c = -1
	goto b
o:
	n = 64000
	goto p
l:
	p = h
	goto e
}
func Fn12862(m *base.Module, l0 int32) int32 {
	a := m.M
	var bc, bd, v, o, S, e, be, bf, w, p, T, bg, bh, U, F, V int32
	var W, bi, X, bj, Y, Z, bk, bl, bm, bn, aa, G, ab, ac, ad, H int32
	var ae, af, x, bo, ag, bp, bq, ah, br, f, q, bs, ai, b, bt, bu int32
	var y, r, aj, bv, bw, ak, I, al, am, bx, an, by, ao, ap, bz, bA int32
	var bB, bC, aq, J, ar, as, at, K, au, av, z, bD, aw, bE, bF, ax int32
	var bG, g, h, bH, ay, bI, az, bJ, aA, aB, bK, bL, bM, bN, aC, c int32
	var bO, bP, A, s, aD, bQ, bR, aE, L, aF, aG, bS, aH, bT, aI, aJ int32
	var bU, bV, bW, bX, aK, N, aL, aM, aN, O, aO, aP, B, bY, aQ, bZ int32
	var b0, aR, b1, i, j, b2, aS, aT, d, b3, b4, C, t, aU, b5, b6 int32
	var aV, P, aW, aX, b7, aY, b8, aZ, a0, b9, ca, cb, cc, a1, Q, a2 int32
	var a3, a4, R, a5, a6, D, cd, a7, ce, cf, a8, cg, k, l, ch, a9 int32
	var E, ci, ba, cj, ck, bb, cl, n, u, cm int32
	bc = m.G0
	m.G0 = bc - 32
	bd = m.G0
	if bd < 0 {
		goto O
	}
	v = -1
	if l0 == 0 {
		n = v
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	if S != 4 {
		goto P
	}
	if o&192 != 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ai == 0 {
		goto k
	}
	b = ai
Q:
	bt = m.G0
	m.G0 = bt - 32
	bu = m.G0
	if bu < 0 {
		goto R
	}
	y = -1
	if b == 0 {
		g = y
		goto b
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj != 4 {
		goto S
	}
	if r&192 != 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ak == 0 {
		goto l
	}
	I = ak
T:
	al = Fn12862(m, I)
	a = m.M
	if al == 1 {
		goto U
	}
	if al != 0 {
		goto l
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	ap = bx&-193 | 128
V:
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(ap)
l:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bz != 0 {
		goto W
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = base.B2i32(bA != 0)
f:
	bH = m.G0
	m.G0 = bH + 32
	if h == 1 {
		goto X
	}
	if h != 0 {
		goto k
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	aB = bI&-193 | 128
Y:
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(aB)
k:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bK != 0 {
		goto Z
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = base.B2i32(bL != 0)
g:
	cm = m.G0
	m.G0 = cm + 32
	return u
O:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = n
	goto g
m:
	n = 1
	goto a
E:
	cl = bb | 64
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(cl)
	goto m
n:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	bb = ck
	goto E
F:
	cj = ba | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(cj)
	u = 0
	goto g
o:
	switch E {
	case 0:
		goto aa
	case 1:
		goto n
	default:
		n = E
		goto a
	}
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aT == 0 {
		n = v
		goto a
	}
	d = aT
ac:
	b3 = m.G0
	m.G0 = b3 - 32
	b4 = m.G0
	if b4 < 0 {
		goto ad
	}
	C = -1
	if d == 0 {
		k = C
		goto c
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if aU != 4 {
		goto ae
	}
	if t&192 != 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aV == 0 {
		goto p
	}
	P = aV
af:
	aW = Fn12862(m, P)
	a = m.M
	if aW == 1 {
		goto ag
	}
	if aW != 0 {
		goto p
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	a0 = b7&-193 | 128
ah:
	*(*uint16)(unsafe.Add(a, uint32(d)+50)) = uint16(a0)
p:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if b9 != 0 {
		goto ai
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = base.B2i32(ca != 0)
h:
	ch = m.G0
	m.G0 = ch + 32
	if l != 1 {
		E = l
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if a9 != 0 {
		d = a9
		goto ac
	}
	goto n
aj:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+48)))
	if bM == 65516 {
		goto m
	}
	bN = 65516
	*(*uint16)(unsafe.Add(a, uint32(l0)+48)) = uint16(bN)
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aC == 0 {
		n = v
		goto a
	}
	c = aC
ak:
	bO = m.G0
	m.G0 = bO - 32
	bP = m.G0
	if bP < 0 {
		goto al
	}
	A = -1
	if c == 0 {
		i = A
		goto d
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD != 4 {
		goto am
	}
	if s&192 != 0 {
		goto q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aE == 0 {
		goto q
	}
	L = aE
an:
	aF = Fn12862(m, L)
	a = m.M
	if aF == 1 {
		goto ao
	}
	if aF != 0 {
		goto q
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	aJ = bS&-193 | 128
ap:
	*(*uint16)(unsafe.Add(a, uint32(c)+50)) = uint16(aJ)
q:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bU != 0 {
		goto aq
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = base.B2i32(bV != 0)
i:
	b2 = m.G0
	m.G0 = b2 + 32
	if j != 1 {
		E = j
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aS != 0 {
		c = aS
		goto ak
	}
	goto n
P:
	if o&64 != 0 {
		goto m
	}
	if o&128 != 0 {
		goto ar
	}
	switch S + 1 {
	case 0:
		goto as
	case 1, 4:
		bb = o
		goto E
	case 2, 3, 6, 7, 8, 9, 10, 20:
		ba = o
		goto F
	default:
		n = v
		goto a
	case 11, 15, 16, 17, 18, 19, 21:
		goto ab
	case 12, 13, 14:
		goto aj
	}
ar:
	u = 0
	goto g
as:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	be = m.G0
	m.G0 = be - 32
	bf = m.G0
	if bf < 0 {
		goto at
	}
	w = -1
	if e == 0 {
		f = w
		goto e
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(e)+50)))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if T != 4 {
		goto au
	}
	if p&192 != 0 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if U == 0 {
		goto r
	}
	F = U
av:
	V = Fn12862(m, F)
	a = m.M
	if V == 1 {
		goto aw
	}
	if V != 0 {
		goto r
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(e)+50)))
	Z = bi&-193 | 128
ax:
	*(*uint16)(unsafe.Add(a, uint32(e)+50)) = uint16(Z)
r:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if bk != 0 {
		goto ay
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	q = base.B2i32(bl != 0)
j:
	bs = m.G0
	m.G0 = bs + 32
	E = q
	goto o
at:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	q = f
	goto j
s:
	f = 1
	goto e
G:
	br = ah | 64
	*(*uint16)(unsafe.Add(a, uint32(e)+50)) = uint16(br)
	goto s
t:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(e)+50)))
	ah = bq
	goto G
H:
	bp = ag | 128
	*(*uint16)(unsafe.Add(a, uint32(e)+50)) = uint16(bp)
	q = 0
	goto j
u:
	switch x {
	case 0:
		goto az
	case 1:
		goto t
	default:
		f = x
		goto e
	}
aA:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if ad == 0 {
		f = w
		goto e
	}
	H = ad
aB:
	ae = Fn12862(m, H)
	a = m.M
	if ae != 1 {
		x = ae
		goto u
	}
	af = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if af != 0 {
		H = af
		goto aB
	}
	goto t
aC:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(e)+48)))
	if bm == 65516 {
		goto s
	}
	bn = 65516
	*(*uint16)(unsafe.Add(a, uint32(e)+48)) = uint16(bn)
	aa = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aa == 0 {
		f = w
		goto e
	}
	G = aa
aD:
	ab = Fn12862(m, G)
	a = m.M
	if ab != 1 {
		x = ab
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(G)+32))
	if ac != 0 {
		G = ac
		goto aD
	}
	goto t
au:
	if p&64 != 0 {
		goto s
	}
	if p&128 != 0 {
		goto aE
	}
	switch T + 1 {
	case 0:
		goto aF
	case 1, 4:
		ah = p
		goto G
	case 2, 3, 6, 7, 8, 9, 10, 20:
		ag = p
		goto H
	default:
		f = w
		goto e
	case 11, 15, 16, 17, 18, 19, 21:
		goto aA
	case 12, 13, 14:
		goto aC
	}
aE:
	q = 0
	goto j
aF:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bh = Fn12862(m, bg)
	a = m.M
	x = bh
	goto u
aG:
	X = 128
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+50)))
	if bj&X != 0 {
		goto aH
	}
	Y = 64
aI:
	Z = Y
	goto ax
aw:
	W = *(*int32)(unsafe.Add(a, uint32(F)+32))
	if W != 0 {
		F = W
		goto av
	}
	goto aG
aH:
	Y = X
	goto aI
ay:
	q = 0
	goto j
az:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(e)+50)))
	ag = bo
	goto H
aJ:
	az = 128
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+50)))
	if bJ&az != 0 {
		goto aK
	}
	aA = 64
aL:
	aB = aA
	goto Y
R:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = g
	goto f
v:
	g = 1
	goto b
I:
	bG = ax | 64
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(bG)
	goto v
w:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	ax = bF
	goto I
J:
	bE = aw | 128
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(bE)
	h = 0
	goto f
x:
	switch z {
	case 0:
		goto aM
	case 1:
		goto w
	default:
		g = z
		goto b
	}
aN:
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if at == 0 {
		g = y
		goto b
	}
	K = at
aO:
	au = Fn12862(m, K)
	a = m.M
	if au != 1 {
		z = au
		goto x
	}
	av = *(*int32)(unsafe.Add(a, uint32(K)+32))
	if av != 0 {
		K = av
		goto aO
	}
	goto w
aP:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	if bB == 65516 {
		goto v
	}
	bC = 65516
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(bC)
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aq == 0 {
		g = y
		goto b
	}
	J = aq
aQ:
	ar = Fn12862(m, J)
	a = m.M
	if ar != 1 {
		z = ar
		goto x
	}
	as = *(*int32)(unsafe.Add(a, uint32(J)+32))
	if as != 0 {
		J = as
		goto aQ
	}
	goto w
S:
	if r&64 != 0 {
		goto v
	}
	if r&128 != 0 {
		goto aR
	}
	switch aj + 1 {
	case 0:
		goto aS
	case 1, 4:
		ax = r
		goto I
	case 2, 3, 6, 7, 8, 9, 10, 20:
		aw = r
		goto J
	default:
		g = y
		goto b
	case 11, 15, 16, 17, 18, 19, 21:
		goto aN
	case 12, 13, 14:
		goto aP
	}
aR:
	h = 0
	goto f
aS:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bw = Fn12862(m, bv)
	a = m.M
	z = bw
	goto x
aT:
	an = 128
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	if by&an != 0 {
		goto aU
	}
	ao = 64
aV:
	ap = ao
	goto V
U:
	am = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if am != 0 {
		I = am
		goto T
	}
	goto aT
aU:
	ao = an
	goto aV
W:
	h = 0
	goto f
aM:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	aw = bD
	goto J
X:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ay != 0 {
		b = ay
		goto Q
	}
	goto aJ
aK:
	aA = az
	goto aL
Z:
	u = 0
	goto g
al:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = i
	goto i
y:
	i = 1
	goto d
K:
	b1 = aR | 64
	*(*uint16)(unsafe.Add(a, uint32(c)+50)) = uint16(b1)
	goto y
z:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	aR = b0
	goto K
L:
	bZ = aQ | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+50)) = uint16(bZ)
	j = 0
	goto i
A:
	switch B {
	case 0:
		goto aW
	case 1:
		goto z
	default:
		i = B
		goto d
	}
aX:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aN == 0 {
		i = A
		goto d
	}
	O = aN
aY:
	aO = Fn12862(m, O)
	a = m.M
	if aO != 1 {
		B = aO
		goto A
	}
	aP = *(*int32)(unsafe.Add(a, uint32(O)+32))
	if aP != 0 {
		O = aP
		goto aY
	}
	goto z
aZ:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+48)))
	if bW == 65516 {
		goto y
	}
	bX = 65516
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(bX)
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aK == 0 {
		i = A
		goto d
	}
	N = aK
a0:
	aL = Fn12862(m, N)
	a = m.M
	if aL != 1 {
		B = aL
		goto A
	}
	aM = *(*int32)(unsafe.Add(a, uint32(N)+32))
	if aM != 0 {
		N = aM
		goto a0
	}
	goto z
am:
	if s&64 != 0 {
		goto y
	}
	if s&128 != 0 {
		goto a1
	}
	switch aD + 1 {
	case 0:
		goto a2
	case 1, 4:
		aR = s
		goto K
	case 2, 3, 6, 7, 8, 9, 10, 20:
		aQ = s
		goto L
	default:
		i = A
		goto d
	case 11, 15, 16, 17, 18, 19, 21:
		goto aX
	case 12, 13, 14:
		goto aZ
	}
a1:
	j = 0
	goto i
a2:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bR = Fn12862(m, bQ)
	a = m.M
	B = bR
	goto A
a3:
	aH = 128
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	if bT&aH != 0 {
		goto a4
	}
	aI = 64
a5:
	aJ = aI
	goto ap
ao:
	aG = *(*int32)(unsafe.Add(a, uint32(L)+32))
	if aG != 0 {
		L = aG
		goto an
	}
	goto a3
a4:
	aI = aH
	goto a5
aq:
	j = 0
	goto i
aW:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	aQ = bY
	goto L
ad:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = k
	goto h
B:
	k = 1
	goto c
M:
	cg = a8 | 64
	*(*uint16)(unsafe.Add(a, uint32(d)+50)) = uint16(cg)
	goto B
C:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	a8 = cf
	goto M
N:
	ce = a7 | 128
	*(*uint16)(unsafe.Add(a, uint32(d)+50)) = uint16(ce)
	l = 0
	goto h
D:
	switch D {
	case 0:
		goto a6
	case 1:
		goto C
	default:
		k = D
		goto c
	}
a7:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if a4 == 0 {
		k = C
		goto c
	}
	R = a4
a8:
	a5 = Fn12862(m, R)
	a = m.M
	if a5 != 1 {
		D = a5
		goto D
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(R)+32))
	if a6 != 0 {
		R = a6
		goto a8
	}
	goto C
a9:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(d)+48)))
	if cb == 65516 {
		goto B
	}
	cc = 65516
	*(*uint16)(unsafe.Add(a, uint32(d)+48)) = uint16(cc)
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if a1 == 0 {
		k = C
		goto c
	}
	Q = a1
ba:
	a2 = Fn12862(m, Q)
	a = m.M
	if a2 != 1 {
		D = a2
		goto D
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	if a3 != 0 {
		Q = a3
		goto ba
	}
	goto C
ae:
	if t&64 != 0 {
		goto B
	}
	if t&128 != 0 {
		goto bb
	}
	switch aU + 1 {
	case 0:
		goto bc
	case 1, 4:
		a8 = t
		goto M
	case 2, 3, 6, 7, 8, 9, 10, 20:
		a7 = t
		goto N
	default:
		k = C
		goto c
	case 11, 15, 16, 17, 18, 19, 21:
		goto a7
	case 12, 13, 14:
		goto a9
	}
bb:
	l = 0
	goto h
bc:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b6 = Fn12862(m, b5)
	a = m.M
	D = b6
	goto D
bd:
	aY = 128
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+50)))
	if b8&aY != 0 {
		goto be
	}
	aZ = 64
bf:
	a0 = aZ
	goto ah
ag:
	aX = *(*int32)(unsafe.Add(a, uint32(P)+32))
	if aX != 0 {
		P = aX
		goto af
	}
	goto bd
be:
	aZ = aY
	goto bf
ai:
	l = 0
	goto h
a6:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	a7 = cd
	goto N
aa:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	ba = ci
	goto F
}
func Fn13314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, w, x, y, o, z, A, c, B, C, D, E, F, G, f, i int32
	var p, H, I, j, q, r, J, s, t, b, K, k, L, N, O, P int32
	var Q, l, R, S, g, u, T, v, d, n, h int32
	var U, V, W int64
	e = 0
	if l0 == e {
		h = e
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w != 31153 {
		h = e
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if x != 0 {
		goto f
	}
g:
	o = 0
	Fn13308(m, l0, o, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l2 < 0 {
		goto h
	}
	c = 0
	if l2 == c {
		d = c
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B == 0 {
		goto i
	}
j:
	U = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if U != 0 {
		goto k
	}
l:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l2) < uint32(G) {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if O != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = l1
	l = l2
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = l
	R = Fn13317(m, l0, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W + base.I64_extend_i32_u(l-g)
	if R == -1 {
		u = g
		goto d
	}
	if g != 0 {
		l = g
		goto p
	}
	n = l2
e:
	h = n
c:
	return h
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y == 0 {
		h = e
		goto c
	}
	goto g
a:
	return 0
h:
	Fn13308(m, l0, -3, 8459359)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
b:
	n = d
	goto e
i:
	C = Fn13315(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		d = c
		goto b
	}
	goto j
k:
	E = Fn13316(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		d = c
		goto b
	}
	goto l
d:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if T != 0 {
		goto q
	}
	v = 0
r:
	d = v
	goto b
m:
	f = l2
	i = l1
s:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if p != 0 {
		goto t
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = j
	q = j
	r = j
u:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = p + r
	t = J + (q - s)
	if uint32(t) < uint32(f) {
		goto v
	}
	b = f
w:
	if b != 0 {
		goto x
	}
y:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = b + K
	V = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V + base.I64_extend_i32_u(b)
	k = f - b
	if k == 0 {
		n = l2
		goto e
	}
	L = Fn13317(m, l0, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != -1 {
		f = k
		i = b + i
		goto s
	}
	u = k
	goto d
t:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	q = H
	r = I
	goto u
v:
	b = t
	goto w
x:
	base.MemoryCopy(m, s, i, b)
	goto y
n:
	P = Fn13317(m, l0, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		d = c
		goto b
	}
	goto o
q:
	v = l2 - u
	goto r
}
func Fn13569(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, z, b, e, A, q, r, B, f, s, C, D, E, F, G, H int32
	var I, J, K, t, i, j, u, v, k, w, L, l, n, g, h, N int32
	var x, y, o, p, d, O int32
	c = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	e = Fn15852(m, l1, 8983775, 674)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if e == 0 {
		d = c
		goto a
	}
	q = 44
	r = Fn27947(m, e, q)
	a = m.M
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if B == q {
		goto j
	}
	f = 0
k:
	if f != 0 {
		goto l
	}
	H = Fn15858(m, e, b+4, b+12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H == 0 {
		d = c
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
m:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if K != 0 {
		goto n
	}
	w = 0
o:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if L == 0 {
		d = w
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == g {
		o = g
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if N != 0 {
		o = g
		goto c
	}
	if l == 1 {
		x = g
		goto d
	}
	if uint32(l) <= 16384 {
		x = l
		goto d
	}
	p = 0
e:
	d = p
a:
	Fn15841(m, e, 8983775, 719)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		m.G0 = b + 16
		return d
	}
b:
	return 0
j:
	f = r
	goto k
l:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(s)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if C == s {
		d = c
		goto a
	}
	D = Fn15858(m, f+1, b+4, b+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == 0 {
		d = c
		goto a
	}
	F = Fn15858(m, e, b+4, b+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto m
	}
	d = c
	goto a
n:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j == 1 {
		u = c
		goto f
	}
	if uint32(j) <= 16384 {
		u = j
		goto f
	}
	k = 0
g:
	w = k
	goto o
f:
	*(*int32)(unsafe.Add(a, uint32(t)+628)) = u
	if i == 1 {
		v = c
		goto h
	}
	if uint32(i) <= 16384 {
		v = i
		goto h
	}
	k = 0
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(t)+632)) = v
	k = 1
	goto g
c:
	p = o
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(h)+2788)) = x
	if n == 1 {
		y = g
		goto i
	}
	if uint32(n) <= 16384 {
		y = n
		goto i
	}
	p = 0
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(h)+2792)) = y
	o = 1
	goto c
}
func Fn13596(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, e, g, l, p, h, f, i, j, n, d, o int32
	var k, q, r, s int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+796))
	if b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+792))
	if c == 0 {
		goto b
	}
	e = l0 + 32
	g = l0 + 36
	if g == b {
		goto c
	}
	if c == e {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+792)) = c
	p = *(*int32)(unsafe.Add(a, uint32(l1)+792))
	*(*int32)(unsafe.Add(a, uint32(p)+796)) = b
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+796)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+788)) = 0
b:
	h = l0 + 32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f == 0 {
		goto e
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)+704))
	q = *(*int64)(unsafe.Add(a, uint32(f)+704))
	if uint64(q) <= uint64(k) {
		goto f
	}
	i = l0 + 36
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	r = *(*int64)(unsafe.Add(a, uint32(j)+704))
	if uint64(k) < uint64(r) {
		goto g
	}
	n = f
h:
	d = *(*int32)(unsafe.Add(a, uint32(n)+796))
	if d == i {
		goto i
	}
	s = *(*int64)(unsafe.Add(a, uint32(d)+704))
	if uint64(k) < uint64(s) {
		n = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+796)) = d
	o = *(*int32)(unsafe.Add(a, uint32(d)+792))
	*(*int32)(unsafe.Add(a, uint32(l1)+792)) = o
	*(*int32)(unsafe.Add(a, uint32(o)+796)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+792)) = l1
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+788)) = l0
	return
c:
	if c != e {
		*(*int32)(unsafe.Add(a, uint32(c)+796)) = g
		*(*int32)(unsafe.Add(a, uint32(g))) = c
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+792)) = e
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+792)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+796)) = l0 + 36
	*(*int32)(unsafe.Add(a, uint32(l1)+788)) = l0
	return
f:
	*(*int32)(unsafe.Add(a, uint32(f)+792)) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+796)) = f
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+792)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+788)) = l0
	return
g:
	*(*int32)(unsafe.Add(a, uint32(j)+796)) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+792)) = j
	*(*int32)(unsafe.Add(a, uint32(i))) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+796)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+788)) = l0
	return
}
func Fn13607(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var u, v, w, x, b, y, k, z, l, n, f, g, c, A, B, C int32
	var d, e, o, D, E, F, G, p, H, I, q, i, j, r, J, K int32
	var L, h, s, N, O, P, t, Q, R int32
	var S int64
	_ = B
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 1 {
		goto h
	}
i:
	R = m.G0
	m.G0 = R + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b = Fn16444(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if b != 0 {
		goto j
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	z = *(*int32)(unsafe.Add(a, uint32(k)+48))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if n == l {
		goto c
	}
	f = l0 + 36
	g = l0 + 32
	c = n
l:
	if l1 != 0 {
		goto m
	}
n:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = Fn15737(m, A, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+796))
	if d == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+792))
	if e == 0 {
		goto d
	}
	if d == f {
		goto o
	}
	if g == e {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+792)) = e
	D = *(*int32)(unsafe.Add(a, uint32(c)+792))
	*(*int32)(unsafe.Add(a, uint32(D)+796)) = d
b:
	*(*int32)(unsafe.Add(a, uint32(c)+796)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+788)) = 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = 1
	if b != 0 {
		goto q
	}
r:
	Fn13588(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
s:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p != 0 {
		c = p
		goto l
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(H)+48)) = z
	if b == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	q = I
u:
	if 0 < q {
		goto e
	}
v:
	Fn16448(m, b)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto i
	}
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9111
	goto k
m:
	S = *(*int64)(unsafe.Add(a, uint32(c)+704))
	if uint64(l1*1000000000) <= uint64(S) {
		goto c
	}
	goto n
o:
	if g != e {
		*(*int32)(unsafe.Add(a, uint32(e)+796)) = f
		*(*int32)(unsafe.Add(a, uint32(f))) = e
		goto b
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(d)+792)) = g
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	goto b
q:
	E = Fn16457(m, b, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto s
	}
	goto r
t:
	q = -1
	goto u
e:
	i = 0
	if b == i {
		h = i
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == 0 {
		h = i
		goto f
	}
	r = j - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = base.B2i32(J != 0) | base.B2i32(j < 3)
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K+r<<2)))
	h = L
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s != 0 {
		goto w
	}
x:
	Fn13588(m, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if b == 0 {
		goto y
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	t = P
z:
	if 0 < t {
		goto e
	}
	goto v
w:
	m.T0[s].(func(*base.Module, int32, int32))(m, l0, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto x
y:
	t = -1
	goto z
}
func Fn14310(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, j, x, y, k, c, l, z, A, S, B, C, n, e, D, T int32
	var U, V, W, E, X, F, b, G, Y, Z, aa, f, o, p, H, q int32
	var I, r, J, ab, K, ac, s, L, N, O, t, P, ad, u, d, ae int32
	var h, v, af, Q, w, R, ag, ah, ai, i int32
	g = 0
	if l1 == g {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if j == 0 {
		i = j
		goto c
	}
	if j == 45 {
		goto e
	}
	y = l1
	k = g
f:
	c = g
	l = 28
g:
	z = y + c
	A = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if uint32(A) <= 127 {
		goto h
	}
	B = 0
i:
	if B != 0 {
		goto j
	}
	if c == 0 {
		goto a
	}
	n = c + k
	if l0 == 0 {
		i = n
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if U&2 != 0 {
		goto l
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	b = e
m:
	if 536870904 < uint32(c) {
		goto d
	}
	G = int32(uint32(l) >> 5)
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Y < G {
		goto n
	}
o:
	f = c
	o = g
	p = z
p:
	H = 8
	if uint32(H) <= uint32(f) {
		goto q
	}
	q = f
r:
	I = 0
	r = p - q
	J = q + 1
s:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	K = (ab - 48) & 255
	if uint32(K) <= 54 {
		goto t
	}
	s = -1
u:
	L = 0
	if L < s {
		goto v
	}
	N = L
w:
	O = I<<4 | N
	t = 1
	P = J - t
	if uint32(t) < uint32(P) {
		I = O
		r = r + t
		J = P
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(ad+o<<2))) = O
	u = 8
	d = o + 1
	if u < f {
		f = f - u
		o = d
		p = p - u
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if 0 < d {
		goto x
	}
	R = d
y:
	if R == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ag == 0 {
		i = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	return n
c:
	return i
a:
	i = 0
	goto c
e:
	x = 1
	y = l1 + x
	k = x
	goto f
h:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[74]))))
	B = base.B2i32(16&S != 0)
	goto i
j:
	C = c + 1
	if C != 536870912 {
		c = C
		l = l + 4
		goto g
	}
	goto a
k:
	D = Fn14340(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if D != 0 {
		b = D
		goto m
	}
	goto a
b:
	return 0
l:
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	Fn14960(m, 8974637, 151, 8687706)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	E = 0
	Fn14961(m, 3, 524550, E, E)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	return 0
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ah != 0 {
		goto a
	}
	Fn14339(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto a
n:
	Z = Fn14342(m, b, G)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z == 0 {
		goto d
	}
	goto o
q:
	q = H
	goto r
t:
	ac = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[75])))
	s = ac
	goto u
v:
	N = s
	goto w
x:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	h = d
	v = ae + d<<2 - 4
B:
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if af != 0 {
		w = h
		goto C
	}
	Q = 1
	if Q < h {
		h = h - Q
		v = v - 4
		goto B
	}
	w = 0
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	R = w
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto A
}
func Fn14665(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, A, B, r, C, D, s, E, F, n, G, l, b, H, t, I int32
	var J, u, K, L, N, v, w, O, P, c, Q, x, o, R, p, S int32
	var T, U, V, d, e, f, g, W, X, q, Y, i, j, k, Z, aa int32
	var y, z, ab int32
	h = 0
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < h {
		goto e
	}
	if l0 != 0 {
		goto f
	}
g:
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8981657, 61, 8723570)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	s = 0
	Fn14961(m, 16, 786690, s, s)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	z = 0
h:
	ab = m.G0
	m.G0 = ab + 32
	return z
e:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if F&2 == 0 {
		goto j
	}
	y = 1
k:
	z = y
	goto h
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		goto i
	}
	goto g
a:
	return 0
j:
	if l1 != 0 {
		l = l1
		b = 0
		goto d
	}
	n = Fn14313(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if n != 0 {
		l = n
		b = n
		goto d
	}
	d = 72
	e = 0
	f = h
	g = 524291
b:
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14960(m, 8981657, d, 8723570)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 16, g, q, q)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	i = q
	j = e
	k = f
c:
	Fn14316(m, j)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn14787(m, k)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	y = i
	goto k
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(H)+40))
	if t == 0 {
		goto l
	}
	L = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l0, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = L
m:
	if v == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w == 0 {
		goto o
	}
	O = Fn14806(m, l0, w, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O <= 0 {
		goto p
	}
	c = Fn14790(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if c == 0 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if R == 0 {
		goto s
	}
	p = 0
	S = Fn14812(m, l0, c, o, p, p, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		i = p
		j = b
		k = c
		goto c
	}
	U = Fn14808(m, l0, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto t
	}
	d = 107
	e = b
	f = c
	g = 122
	goto b
l:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8987316, 645, 8470542)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 16, 786689, u, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	v = 0
	goto m
n:
	d = 79
	e = b
	f = h
	g = 118
	goto b
o:
	d = 85
	e = b
	f = h
	g = 113
	goto b
p:
	d = 89
	e = b
	f = h
	g = 107
	goto b
q:
	x = 0
	i = x
	j = b
	k = x
	goto c
r:
	i = 0
	j = b
	k = c
	goto c
s:
	d = 100
	e = b
	f = c
	g = 128
	goto b
t:
	i = 1
	j = b
	k = c
	goto c
}
func Fn14802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bn, bo, am, an, bp, bq, br, ao, ap, bs, K, bt, b, aq, bu, L int32
	var e, bv, f, bw, g, bx, h, by, i, bz, d, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, ar, as, N, t, bJ, o, at, au, av, bK, bL, O int32
	var P, aw, ax, ay, az, aA, u, v, aB, aC, Q, w, bM, p, aD, aE int32
	var aF, bN, bO, R, S, aG, aH, aI, aJ, aK, x, y, aL, aM, T, z int32
	var bP, q, aN, aO, aP, bQ, bR, U, V, aQ, aR, aS, aT, aU, A, B int32
	var bS, bT, bU, bV, j, k, aV, aW, W, C, bW, r, aX, aY, aZ, bX int32
	var bY, X, Y, a0, a1, a2, a3, a4, D, E, l, Z, n, bZ, b0, a5 int32
	var a6, aa, F, b1, s, a7, a8, a9, b2, b3, ab, ac, ba, bb, bc, bd int32
	var be, G, H, c, bf, b4, bg, ad, b5, I, bh, J, ae, af, bi, bj int32
	var b6, b7, ag, ah, ai, bk, b8, b9, aj, ca, cb, bl, bm, cc, ak, al int32
	var cd int32
	bn = m.G0
	m.G0 = bn - 32
	bo = m.G0
	if bo < 0 {
		goto y
	}
	am = 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	bp = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if bp != br {
		ak = am
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao == 0 {
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ap == 0 {
		goto n
	}
	if ao != ap {
		ak = am
		goto h
	}
n:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bs&2 != 0 {
		goto z
	}
	if l2 != 0 {
		b = l2
		aq = 0
		goto o
	}
	K = Fn14313(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	if K != 0 {
		b = K
		aq = K
		goto o
	}
	al = -1
p:
	cd = m.G0
	m.G0 = cd + 32
	return al
y:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	al = ak
	goto p
z:
	al = 0
	goto p
o:
	Fn14317(m, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	L = -1
	e = Fn14319(m, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	f = Fn14319(m, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	g = Fn14319(m, b)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	h = Fn14319(m, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	i = Fn14319(m, b)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	d = Fn14319(m, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	if d == 0 {
		c = L
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+28))
	bD = m.T0[bC].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, e, f, g, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	if bD == 0 {
		goto A
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+28))
	bH = m.T0[bG].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, h, i, d, b)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	if bH == 0 {
		goto B
	}
	if h != 0 {
		goto C
	}
	ar = 0
D:
	if ar == 0 {
		goto E
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if N != 0 {
		goto F
	}
	t = 1
G:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if N != bJ {
		u = t
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	at = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if at < o {
		u = t
		goto c
	}
	if N != 0 {
		goto H
	}
	au = -1
I:
	if o < at {
		goto q
	}
	if o <= 0 {
		goto J
	}
	av = o<<2 - 4
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	O = av + bK
	P = bL + av
	aw = o + 1
K:
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	ay = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(ay) < uint32(ax) {
		u = t
		goto c
	}
	if uint32(ax) < uint32(ay) {
		goto q
	}
	az = 4
	aA = aw - 1
	if 2 <= aA {
		O = O - az
		P = P - az
		aw = aA
		goto K
	}
	v = 0
i:
	if v != 0 {
		goto L
	}
	if i != 0 {
		goto M
	}
	aB = 0
N:
	if aB == 0 {
		goto O
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if Q != 0 {
		goto P
	}
	w = 1
Q:
	bM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if Q != bM {
		x = w
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aD < p {
		x = w
		goto d
	}
	if Q != 0 {
		goto R
	}
	aE = -1
S:
	if p < aD {
		goto r
	}
	if p <= 0 {
		goto T
	}
	aF = p<<2 - 4
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	R = aF + bN
	S = bO + aF
	aG = p + 1
U:
	aH = *(*int32)(unsafe.Add(a, uint32(R)))
	aI = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(aI) < uint32(aH) {
		x = w
		goto d
	}
	if uint32(aH) < uint32(aI) {
		goto r
	}
	aJ = 4
	aK = aG - 1
	if 2 <= aK {
		R = R - aJ
		S = S - aJ
		aG = aK
		goto U
	}
	y = 0
j:
	if y != 0 {
		goto V
	}
	if d != 0 {
		goto W
	}
	aL = 0
X:
	if aL == 0 {
		goto Y
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if T != 0 {
		goto Z
	}
	z = 1
aa:
	bP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if T != bP {
		A = z
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aN < q {
		A = z
		goto e
	}
	if T != 0 {
		goto ab
	}
	aO = -1
ac:
	if q < aN {
		goto s
	}
	if q <= 0 {
		goto ad
	}
	aP = q<<2 - 4
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	U = aP + bQ
	V = bR + aP
	aQ = q + 1
ae:
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	aS = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(aS) < uint32(aR) {
		A = z
		goto e
	}
	if uint32(aR) < uint32(aS) {
		goto s
	}
	aT = 4
	aU = aQ - 1
	if 2 <= aU {
		U = U - aT
		V = V - aT
		aQ = aU
		goto ae
	}
	B = 0
k:
	if B != 0 {
		goto af
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = Fn14803(m, l0, bS, bT, b)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	if bU != 0 {
		goto ag
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		c = L
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		c = L
		goto a
	}
	if k != 0 {
		goto ah
	}
	aV = 0
ai:
	if aV == 0 {
		goto aj
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if W != 0 {
		goto ak
	}
	C = 1
al:
	bW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if W != bW {
		D = C
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aX < r {
		D = C
		goto f
	}
	if W != 0 {
		goto am
	}
	aY = -1
an:
	if r < aX {
		goto t
	}
	if r <= 0 {
		goto ao
	}
	aZ = r<<2 - 4
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	X = aZ + bX
	Y = bY + aZ
	a0 = r + 1
ap:
	a1 = *(*int32)(unsafe.Add(a, uint32(X)))
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(a2) < uint32(a1) {
		D = C
		goto f
	}
	if uint32(a1) < uint32(a2) {
		goto t
	}
	a3 = 4
	a4 = a0 - 1
	if 2 <= a4 {
		X = X - a3
		Y = Y - a3
		a0 = a4
		goto ap
	}
	E = 0
l:
	if E != 0 {
		c = 1
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bZ == Z {
		c = Z
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if b0 == 0 {
		c = Z
		goto a
	}
	if l != 0 {
		goto aq
	}
	a5 = 0
ar:
	if a5 == 0 {
		goto as
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aa != 0 {
		goto at
	}
	F = 1
au:
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aa != b1 {
		G = F
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if a7 < s {
		G = F
		goto g
	}
	if aa != 0 {
		goto av
	}
	a8 = -1
aw:
	if s < a7 {
		goto u
	}
	if s <= 0 {
		goto ax
	}
	a9 = s<<2 - 4
	b2 = *(*int32)(unsafe.Add(a, uint32(n)))
	b3 = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = a9 + b2
	ac = b3 + a9
	ba = s + 1
ay:
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	bc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(bc) < uint32(bb) {
		G = F
		goto g
	}
	if uint32(bb) < uint32(bc) {
		goto u
	}
	bd = 4
	be = ba - 1
	if 2 <= be {
		ab = ab - bd
		ac = ac - bd
		ba = be
		goto ay
	}
	H = 0
m:
	c = base.B2i32(H != 0)
a:
	if b != 0 {
		goto az
	}
v:
	Fn14316(m, aq)
	a = m.M
	cc = m.ExcPending
	if cc == 0 {
		ak = c
		goto h
	}
b:
	return 0
A:
	c = 1
	goto a
B:
	c = 1
	goto a
C:
	ar = e
	goto D
E:
	if e != 0 {
		goto aA
	}
	as = base.B2i32(h != 0)
aB:
	v = as
	goto i
aA:
	as = -1
	goto aB
F:
	t = -1
	goto G
c:
	v = u
	goto i
H:
	au = 1
	goto I
q:
	u = au
	goto c
J:
	v = 0
	goto i
L:
	c = 1
	goto a
M:
	aB = f
	goto N
O:
	if f != 0 {
		goto aC
	}
	aC = base.B2i32(i != 0)
aD:
	y = aC
	goto j
aC:
	aC = -1
	goto aD
P:
	w = -1
	goto Q
d:
	y = x
	goto j
R:
	aE = 1
	goto S
r:
	x = aE
	goto d
T:
	y = 0
	goto j
V:
	c = 1
	goto a
W:
	aL = g
	goto X
Y:
	if g != 0 {
		goto aE
	}
	aM = base.B2i32(d != 0)
aF:
	B = aM
	goto k
aE:
	aM = -1
	goto aF
Z:
	z = -1
	goto aa
e:
	B = A
	goto k
ab:
	aO = 1
	goto ac
s:
	A = aO
	goto e
ad:
	B = 0
	goto k
af:
	c = 1
	goto a
ag:
	c = 1
	goto a
ah:
	aV = j
	goto ai
aj:
	if j != 0 {
		goto aG
	}
	aW = base.B2i32(k != 0)
aH:
	E = aW
	goto l
aG:
	aW = -1
	goto aH
ak:
	C = -1
	goto al
f:
	E = D
	goto l
am:
	aY = 1
	goto an
t:
	D = aY
	goto f
ao:
	E = 0
	goto l
aq:
	a5 = n
	goto ar
as:
	if n != 0 {
		goto aI
	}
	a6 = base.B2i32(l != 0)
aJ:
	H = a6
	goto m
aI:
	a6 = -1
	goto aJ
at:
	F = -1
	goto au
g:
	H = G
	goto m
av:
	a8 = 1
	goto aw
u:
	G = a8
	goto g
ax:
	H = 0
	goto m
az:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bf != 0 {
		goto aK
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bg = b4 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bg
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = *(*int32)(unsafe.Add(a, uint32(b5+bg<<2)))
	if uint32(ad) <= uint32(I) {
		goto w
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = ad - I
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bh - J
	ae = 1
	af = (bh - ae) & 15
	if J&ae == 0 {
		ag = J
		ah = af
		goto x
	}
	bi = 1
	bj = J - bi
	if af != 0 {
		ag = bj
		ah = af - bi
		goto x
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b7
	ag = bj
	ah = 15
x:
	if ad == I+ae {
		goto w
	}
	ai = ah
	bk = ag
aL:
	if ai == 0 {
		goto aM
	}
	aj = ai - 1
aN:
	if aj != 0 {
		goto aO
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cb
	bl = 15
aP:
	bm = bk - 2
	if bm != 0 {
		ai = bl
		bk = bm
		goto aL
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	goto v
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bf - 1
	goto v
aM:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b9
	aj = 15
	goto aN
aO:
	bl = aj - 1
	goto aP
}
func Fn14953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, d, t, u, v, h, w, x, y, i, z, j, A, B, k int32
	var l, e, c, f, n, o, C, p, q, r, D, E, F, g, G, H int32
	var I, J, K int32
	_, _, _, _ = A, E, G, J
	s = m.G0
	b = s - 384
	m.G0 = b
	if l3 == 0 {
		goto c
	}
	if l0 < 0 {
		goto e
	}
	d = int32(uint32(l0) >> 23)
f:
	t = Fn16044(m, 25696060, 9750)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[76]))
	if v == 0 {
		goto b
	}
	if l0 < 0 {
		goto g
	}
	h = l0 & -8388608
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	w = *(*int32)(unsafe.Add(a, _consts[77]))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.B2i32(x == 1) == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[78]))
	i = Fn15738(m, y, b - -64)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j != 0 {
		k = j
		goto i
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	A = Fn14270(m, b+320, 64, 9228405, b+48)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = b + 320
i:
	if l0 < 0 {
		goto j
	}
	l = 8388607
k:
	e = l & l0
	if l0 < 0 {
		goto l
	}
	r = Fn14954(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if r != 0 {
		g = r
		goto d
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e & 2139357183
	E = Fn14270(m, b - -64, 256, 9228393, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = b - -64
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	G = Fn14270(m, l2, l3, 8560926, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn27955(m, l2)
	a = m.M
	if I != l3-1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	J = Fn14270(m, l2, l3, 8416861, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	m.G0 = b + 384
	return
e:
	d = 2
	goto f
a:
	return
g:
	h = 16777216
	goto h
j:
	l = 2147483647
	goto k
l:
	c = b - -64
	f = Fn27759(m, e)
	a = m.M
	n = Fn27955(m, f)
	a = m.M
	if 256 <= uint32(n) {
		goto n
	}
	p = n + 1
	if p != 0 {
		goto o
	}
p:
	q = 0
q:
	if q != 0 {
		goto m
	}
	g = c
	goto d
n:
	o = 255
	base.MemoryCopy(m, c, f, o)
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(C)
	q = 68
	goto q
o:
	base.MemoryCopy(m, c, f, p)
	goto p
}
func Fn15367(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, b, aa, ab, ac, ad, c, y, ae, af, q, j, r, ag, z, ah int32
	var A, B, e, ai, f, C, D, E, F, G, H, I, J, K, L, N int32
	var O, aj, ak, s, k, t, P, g, u, al, d, h, i, v, w, x int32
	var Q, am, an int32
	var R, ao, ap, aq, ar, as, at, S, au, T, av, U, V, W, aw, ax int64
	var ay, az, aA, aB, aC, aD, aE, X, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var l, n, aN, aO, aP, o, p, Y int64
	_ = aw
	Z = m.G0
	b = Z - 768
	m.G0 = b
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = R
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = at
	aa = base.I32_wrap_i64(R) & 252
	*(*uint8)(unsafe.Add(a, uint32(b)+320)) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+375)))
	ac = ab | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+375)) = uint8(ac)
	Fn15357(m, b+256, b+320, 56)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = b + 256
	y = 0
	ae = m.G0
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	q = y - af&1
	*(*int32)(unsafe.Add(a, uint32(ae-16)+12)) = q
	j = y
	S = 0
c:
	r = c + j
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[79])))
	au = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	T = base.I64_extend_i32_u(ag&q) + (S + au)
	*(*uint32)(unsafe.Add(a, uint32(r))) = uint32(T)
	z = r + 4
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80])))
	av = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	U = 32
	V = base.I64_extend_i32_u(ah&q) + (av + int64(uint64(T)>>(uint(U)%64)))
	*(*uint32)(unsafe.Add(a, uint32(z))) = uint32(V)
	W = int64(uint64(V) >> (uint(U) % 64))
	A = j + 8
	if A != 56 {
		j = A
		S = W
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = 31
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B<<(uint(e)%32) | int32(uint32(ai)>>(uint(f)%32))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C<<(uint(e)%32) | int32(uint32(D)>>(uint(f)%32))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D<<(uint(e)%32) | int32(uint32(B)>>(uint(f)%32))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E<<(uint(e)%32) | int32(uint32(C)>>(uint(f)%32))
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F<<(uint(e)%32) | int32(uint32(E)>>(uint(f)%32))
	G = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G<<(uint(e)%32) | int32(uint32(F)>>(uint(f)%32))
	H = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H<<(uint(e)%32) | int32(uint32(G)>>(uint(f)%32))
	I = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = I<<(uint(e)%32) | int32(uint32(H)>>(uint(f)%32))
	J = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = J<<(uint(e)%32) | int32(uint32(I)>>(uint(f)%32))
	K = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = K<<(uint(e)%32) | int32(uint32(J)>>(uint(f)%32))
	L = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = L<<(uint(e)%32) | int32(uint32(K)>>(uint(f)%32))
	N = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = N<<(uint(e)%32) | int32(uint32(L)>>(uint(f)%32))
	O = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = base.I32_wrap_i64(W)<<(uint(e)%32) | int32(uint32(O)>>(uint(f)%32))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = O<<(uint(e)%32) | int32(uint32(N)>>(uint(f)%32))
	aj = *(*int32)(unsafe.Add(a, _consts[81]))
	Fn15360(m, b, aj, b+256)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	s = b + 384
	base.MemoryCopy(m, s, b, int32(256))
	k = b + 704
	Fn15344(m, k, s)
	a = m.M
	t = b + 640
	aw = Fn15352(m, t, k)
	a = m.M
	Fn15344(m, k, t)
	a = m.M
	Fn15342(m, t, k, s)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aE
	P = b + 512
	g = b + 448
	Fn15342(m, P, b+576, g)
	a = m.M
	Fn15344(m, g, P)
	a = m.M
	u = 0
	X = 0
	al = m.G0
	d = al - 80
	m.G0 = d
	aF = *(*int64)(unsafe.Add(a, uint32(g)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(g)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aM
	Fn15346(m, d+16)
	a = m.M
	h = u
	l = X
	n = X
	i = u
	v = u
d:
	if 7 < uint32(h) {
		w = h
		o = l
		p = n
		x = i
		goto b
	}
	if 7 < uint32(i) {
		w = h
		o = l
		p = n
		x = i
		goto b
	}
	aN = *(*int64)(unsafe.Add(a, uint32(d+16+i<<3)))
	Fn27986(m, d, aN, 0, h)
	a = m.M
	aO = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aP = *(*int64)(unsafe.Add(a, uint32(d)))
	w = h | 56
	o = aO | l
	p = aP | n
	x = i + 1
b:
	*(*uint8)(unsafe.Add(a, uint32(l0+v))) = uint8(p)
	Y = 8
	Q = v + 1
	if Q != 56 {
		h = w - 8
		l = int64(uint64(o) >> (uint(Y) % 64))
		n = o<<56 | int64(uint64(p)>>(uint(Y)%64))
		i = x
		v = Q
		goto d
	}
	m.G0 = d + 80
	Fn15844(m, b+384, 256)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn15844(m, b, 256)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		m.G0 = b + 768
		return
	}
a:
	return
}
func Fn15492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, b, k, t, u, g, v, w, x, y, h, z, d, A, f, l int32
	var n, o, p, B, C, D, E, F, G, e, H, I, i, J, K, L int32
	var j, N, O, P, Q, q, R, S, c int32
	var r int64
	s = m.G0
	b = s - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if l0 != 0 {
		goto d
	}
e:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8987335, 150, 8717375)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 6, 218, g, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = g
b:
	m.G0 = b + 80
	return c
f:
	w = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if w == 0 {
		goto g
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if A == d {
		e = d
		goto c
	}
	f = b + 32
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(f))) = 8773817
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = r
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+60))
	if o == l {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = m.T0[o].(func(*base.Module, int32, int32) int32)(m, D, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		e = d
		goto c
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = G
c:
	if l1 == 0 {
		goto j
	}
	if uint32(l3) < uint32(e) {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+40))
	q = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, O, l1, b+8, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if l2 == 0 {
		c = q
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = S
	c = q
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != 0 {
		goto f
	}
	goto e
a:
	return 0
g:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8987335, 154, 8717375)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 6, 188, h, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = h
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(n)+56))
	if p == 0 {
		e = d
		goto c
	}
	B = m.T0[p].(func(*base.Module, int32) int32)(m, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto i
	}
	e = d
	goto c
j:
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		c = 1
		goto b
	}
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8987335, 161, 8717375)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 6, 786690, i, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = i
	goto b
k:
	Fn14959(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14960(m, 8987335, 168, 8717375)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 6, 155, j, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = j
	goto b
}
func Fn15834(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, u, v, b, w, x, l, y, n, e, i, g, z, A, B, c int32
	var o, d, f, j, k, C, h, D, p, E, q, r, F, s, G, H int32
	var I, J, K int32
	t = Fn16044(m, 25697156, 10105)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[82]))
	if v == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[83]))
	if b == 0 {
		goto a
	}
	if l1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = 0
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	n = y
i:
	if 0 < n {
		goto j
	}
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l1 != 0 {
		goto l
	}
a:
	return
b:
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 1 {
		goto g
	}
	goto a
h:
	n = -1
	goto i
j:
	e = 0
m:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	g = 0
	if i == g {
		c = g
		goto c
	}
	if e < 0 {
		c = g
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if z <= e {
		c = g
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A+e<<2)))
	c = B
c:
	if c == 0 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto o
	}
	f = o
	k = 0
	d = f
	j = k
d:
	if l1 == 0 {
		goto p
	}
q:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
s:
	Fn15841(m, d, 8986144, 472)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if h != 0 {
		f = h
		d = f
		goto d
	}
o:
	if l1 == 0 {
		goto e
	}
	Fn15841(m, c, 8986144, 479)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
e:
	q = e + 1
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r == 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	s = F
u:
	if q < s {
		e = q
		goto m
	}
	goto k
n:
	if l1 != 0 {
		goto a
	}
	return
v:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p != 0 {
		f = p
		k = d
		d = f
		j = k
		goto d
	}
	goto e
p:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C != l0 {
		goto v
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h
	goto s
t:
	s = -1
	goto u
l:
	Fn16043(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn16448(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	Fn15841(m, b, 8986144, 484)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn16654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, E, F, v, f, g, G, H, I, d, h, J, i, j, w, k int32
	var K, L, N, O, l, n, x, o, P, Q, R, S, p, q, y, r int32
	var T, U, V, W, s, t, z, u, X, Y, Z, A, aa, B, ab, ac int32
	var C, ad, b, c, ae, af, D, ag, ah int32
	e = Fn14131(m, 23555800)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if e != 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	Fn14960(m, 8975066, 43, 8703952)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	C = 0
	Fn14961(m, 34, 524301, C, C)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	return 0
a:
	Fn14959(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	Fn14960(m, 8975066, c, 8703952)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	D = 0
	Fn14961(m, 34, b, D, D)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	Fn14126(m, e, 23555800)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		return 0
	}
b:
	return 0
e:
	if l2 == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = F
g:
	if 0 < v {
		goto h
	}
i:
	return e
f:
	v = -1
	goto g
h:
	f = 0
j:
	g = 0
	if l2 == g {
		d = g
		goto d
	}
	if f < 0 {
		d = g
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if G <= f {
		d = g
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H+f<<2)))
	d = I
d:
	if d == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = Fn27948(m, h, 8704193)
	a = m.M
	if J == 0 {
		goto k
	}
	O = Fn27948(m, h, 8704247)
	a = m.M
	if O == 0 {
		goto l
	}
	S = Fn27948(m, h, 8449949)
	a = m.M
	if S == 0 {
		goto m
	}
	W = Fn27948(m, h, 8449962)
	a = m.M
	if W != 0 {
		goto n
	}
	s = 524301
	t = 77
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z == 0 {
		b = s
		c = t
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if u == 0 {
		b = s
		c = t
		goto a
	}
	X = Fn27955(m, u)
	a = m.M
	Y = Fn14081(m, z, u, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y == 0 {
		b = s
		c = t
		goto a
	}
c:
	A = f + 1
	if l2 == 0 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = aa
p:
	if A < B {
		f = A
		goto j
	}
	goto i
k:
	i = 524301
	j = 56
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w == 0 {
		b = i
		c = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k == 0 {
		b = i
		c = j
		goto a
	}
	K = Fn27955(m, k)
	a = m.M
	L = Fn14081(m, w, k, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		b = i
		c = j
		goto a
	}
	goto c
l:
	l = 524301
	n = 63
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x == 0 {
		b = l
		c = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o == 0 {
		b = l
		c = n
		goto a
	}
	P = Fn27955(m, o)
	a = m.M
	Q = Fn14081(m, x, o, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q == 0 {
		b = l
		c = n
		goto a
	}
	goto c
m:
	p = 524301
	q = 70
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y == 0 {
		b = p
		c = q
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r == 0 {
		b = p
		c = q
		goto a
	}
	T = Fn27955(m, r)
	a = m.M
	U = Fn14081(m, y, r, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U != 0 {
		goto c
	}
	b = p
	c = q
	goto a
n:
	b = 524550
	c = 81
	goto a
o:
	B = -1
	goto p
}
func Fn16781(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, b, c, J, K, s, L, N, l, O, e, g, P, Q, R, d int32
	var t, S, f, h, n, T, o, U, u, v, V, w, i, p, W, q int32
	var X, x, y, Y, z, A, Z, B, aa, C, ab, ac, ad, r, ae, af int32
	var ag, ah, D, j, ai, aj, ak, al, am, E, an, F, ao, ap, G, aq int32
	var H, ar, as, k int32
	I = m.G0
	b = I - 32
	m.G0 = b
	c = Fn16444(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
h:
	if c != 0 {
		goto i
	}
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8983666, 97, 9106402)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 34, 524303, l, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = l
b:
	m.G0 = b + 32
	return k
j:
	e = 0
k:
	g = 0
	if l2 == g {
		d = g
		goto c
	}
	if e < 0 {
		d = g
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if P <= e {
		d = g
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q+e<<2)))
	d = R
c:
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t == 0 {
		goto l
	}
	f = t
m:
	h = f
	n = 8443876
n:
	T = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	o = Fn15801(m, T)
	a = m.M
	U = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	u = Fn15801(m, U)
	a = m.M
	if o != u {
		w = u
		goto o
	}
	v = 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if V != 0 {
		h = h + v
		n = n + v
		goto n
	}
	w = o
o:
	if o-w != 0 {
		goto p
	}
	A = 23561776
q:
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	D = Z
r:
	j = Fn14086(m, 2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	aj = Fn14032(m, j, D)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto d
	}
	al = Fn16457(m, c, j)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al <= 0 {
		goto d
	}
	E = e + 1
	if l2 == 0 {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = an
t:
	if F <= E {
		k = c
		goto b
	}
	e = E
	goto k
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10663
	goto h
i:
	if l2 == 0 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = K
v:
	if s <= 0 {
		k = c
		goto b
	}
	goto j
u:
	s = -1
	goto v
e:
	Fn16460(m, c, 10664)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn14084(m, H)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	k = 0
	goto b
w:
	Fn14959(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn14960(m, 8983666, 125, 9106402)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	G = 0
	Fn14961(m, 34, 524301, G, G)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	H = j
	goto e
l:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = S
	goto m
x:
	B = Fn27940(m, f, b+28, 10)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ab != 0 {
		goto f
	}
	if f == C {
		goto f
	}
	if uint32(B) < 65536 {
		D = B
		goto r
	}
f:
	Fn14959(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn14960(m, 8983666, 116, 9106402)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 34, 143, r, r)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9155146
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(b))) = 9155195
	Fn14957(m, 4, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	H = r
	goto e
p:
	i = f
	p = 9188401
y:
	W = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	q = Fn15801(m, W)
	a = m.M
	X = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	x = Fn15801(m, X)
	a = m.M
	if q != x {
		z = x
		goto z
	}
	y = 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if Y != 0 {
		i = i + y
		p = p + y
		goto y
	}
	z = q
z:
	if q-z != 0 {
		goto x
	}
	A = 23561784
	goto q
d:
	goto w
s:
	F = -1
	goto t
}
func Fn17658(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, N, b, O, i, j, r, s, c, P, k, d, t, u, v, w int32
	var e, l, f, x, g, h, y, z, A, n, B, C, D, E, F, o int32
	var G, H, I, p, J, K, L int32
	q = 0
	N = m.G0
	b = N - 16
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = O
	j = q
a:
	if uint32(i) < 10 {
		L = q
		goto b
	}
	r = 10
	s = i - r
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + r
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = 524288
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = 1048575
	v = t & u
	w = d - v
	e = 31
	l = w >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	f = -1
	x = l ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	g = l0 + j
	h = 8904705
	*(*int32)(unsafe.Add(a, uint32(g))) = x&w | l&(h-v)
	y = 12
	z = k<<(uint(y)%32)&1044480 | int32(uint32(t)>>20)
	A = d - z
	n = A >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	B = n ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	C = 4
	*(*int32)(unsafe.Add(a, uint32(g+C))) = B&A | n&(h-z)
	D = 8
	E = int32(uint32(k)>>(uint(D)%32)) & u
	F = d - E
	o = F >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	G = o ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(g+D))) = G&F | o&(h-E)
	H = P<<(uint(C)%32) | int32(uint32(k)>>28)
	I = d - H
	p = I >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	J = p ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(g+y))) = J&I | p&(h-H)
	K = j + 16
	if K != 1024 {
		i = s
		j = K
		goto a
	}
	L = 1
b:
	return L
}
func Fn17659(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, J, b, K, c, j, r, s, d, L, k, e, t, u, v, w int32
	var f, l, g, x, h, i, y, z, n, A, B, C, D, o, E, F int32
	var G, p, H, I int32
	q = 0
	J = m.G0
	b = J - 16
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = q
	j = K
a:
	if uint32(j) < 9 {
		I = q
		goto b
	}
	r = 9
	s = j - r
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + r
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = 131072
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = 262143
	v = t & u
	w = e - v
	f = 31
	l = w >> (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	g = -1
	x = l ^ g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	h = l0 + c
	i = 8511489
	*(*int32)(unsafe.Add(a, uint32(h))) = x&w | l&(i-v)
	y = k<<14&245760 | int32(uint32(t)>>18)
	z = e - y
	n = z >> (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	A = n ^ g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	B = 4
	*(*int32)(unsafe.Add(a, uint32(h+B))) = A&z | n&(i-y)
	C = int32(uint32(k)>>(uint(B)%32)) & u
	D = e - C
	o = D >> (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	E = o ^ g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(h+8))) = E&D | o&(i-C)
	F = L<<10 | int32(uint32(k)>>22)
	G = e - F
	p = G >> (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	H = p ^ g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(h+12))) = H&G | p&(i-F)
	if uint32(c) < 1008 {
		c = c + 16
		j = s
		goto a
	}
	I = 1
b:
	return I
}
func Fn18569(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, d, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T int32
	var U, c, e int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn15839(m, 60, 8984205, 132)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
c:
	return 0
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = Fn15488(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = Fn17078(m, j, k, b+16, b+20)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = Fn17078(m, o, p, b+24, b+28)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	u = Fn17078(m, s, t, b+32, b+36)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	y = Fn17078(m, w, x, b+40, b+44)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
		B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
		C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
		U = *(*int64)(unsafe.Add(a, uint32(l0)+52))
		*(*int64)(unsafe.Add(a, uint32(b)+52)) = U
		return b
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15487(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn15843(m, G, H, 8984205, 158)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn15843(m, J, K, 8984205, 159)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15843(m, N, O, 8984205, 160)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	R = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn15843(m, Q, R, 8984205, 161)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = c
	e = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32
	Fn15841(m, b, 8984205, 148)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn18692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, p, d, q, e, r, s, t, u, v, w, x, y, z, A, g int32
	var B, C, b, D, E, F, G, f, H, I, J, j, K, k, L, N int32
	var l, O, P, Q, R, S, n, T, U, V, W, h, X, Y, Z, o int32
	var aa, c int32
	i = 0
	p = m.G0
	d = p - 144
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 1 {
		goto e
	}
	Fn14959(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn14960(m, 8980145, 788, 8789648)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 57, 125, o, o)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = -2
b:
	m.G0 = d + 144
	return c
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l1 == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(s) < uint32(t) {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if x != l4 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(g)+44))
	C = *(*int32)(unsafe.Add(a, uint32(g)+48))
	b = Fn14783(m, B, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = Fn14773(m, b, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto c
	}
	f = 0
	H = Fn14778(m, b, l3, l4, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto i
	}
c:
	Fn14757(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	Fn14757(m, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = j
	goto b
f:
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	c = 1
	goto b
g:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8980145, 734, 8631011)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14961(m, 57, 142, 8711399, 0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		c = i
		goto b
	}
a:
	return 0
h:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8980145, 738, 8631011)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14961(m, 57, 158, 8410293, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = i
	goto b
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(k)+8))
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = Fn14824(m, L, N, 4, d, 133, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if l == 0 {
		h = f
		goto d
	}
	if l4 != l {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = Fn18690(m, l0, l1, n, b, n, T, l3, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		h = f
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = W
	h = 1
d:
	Fn14757(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = h
	goto b
j:
	Fn14959(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14960(m, 8980145, 749, 8631011)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14961(m, 57, 158, 8409588, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14757(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = f
	goto b
}
func Fn18931(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, A, c, q, r, e, h, i, k, j, l, B, C, D, s, E int32
	var F, G, n, d, o, f, t, u, v, H, I, J, K, w, L, x int32
	var y, z, N, O, P, Q, R, p, S, T, b int32
	g = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	if l0 == g {
		goto g
	}
	q = 1
	if l1 == 0 {
		b = q
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r == 0 {
		b = q
		goto b
	}
	e = l1
	h = 0
	i = r
	k = g
	j = g
	l = g
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch B - 112 {
	case 0:
		goto i
	default:
		n = h
		d = k
		o = j
		f = l
	case 3:
		goto j
	}
c:
	t = e + 20
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 0 {
		e = t
		h = n
		i = u
		k = d
		j = o
		l = f
		goto h
	}
	if d != 0 {
		goto k
	}
l:
	if f == 0 {
		goto m
	}
	x = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = x
	y = 64
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	z = l0 + 80
	N = Fn15926(m, f, z, y, c+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto n
	}
d:
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14960(m, 8975846, 713, 8530756)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 57, 154, p, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15844(m, x, 64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	b = p
b:
	m.G0 = c + 16
	return b
g:
	b = g
	goto b
e:
	n = h
	d = k
	o = j
	f = l
	goto c
f:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8964446, s, 8614229)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	Fn14961(m, 57, 252, 8908320, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = 0
	goto b
j:
	D = Fn27948(m, 8933189, i+1)
	a = m.M
	if D != 0 {
		goto e
	}
	if j == 0 {
		n = h
		d = k
		o = e
		f = e
		goto c
	}
	s = 374
	goto f
i:
	C = Fn27948(m, 8549525, i+1)
	a = m.M
	if C != 0 {
		goto e
	}
	if h == 0 {
		n = e
		d = e
		o = j
		f = l
		goto c
	}
	s = 363
	goto f
a:
	return 0
k:
	v = 0
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if H != 4 {
		b = v
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15841(m, I, 8975846, 699)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = Fn15852(m, K, 8975846, 700)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	if w == 0 {
		b = v
		goto b
	}
	goto l
m:
	b = 1
	goto b
n:
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if P == 64 {
		b = 1
		goto b
	}
	goto d
	goto d
}
func Fn19016(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, u, v, b, w, c, x, l, f, y, d, z, g, h, i int32
	var n, A, B, C, D, E, F, G, H, I, e, j, J, o, K, L int32
	var N, O, P, p, Q, R, S, T, U, V, W, k, X, q, Y, Z int32
	var aa, r, ab int32
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = Fn17899(m, u, v, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
h:
	r = 0
i:
	ab = m.G0
	m.G0 = ab + 32
	return r
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	c = Fn17894(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	y = m.G0
	d = y - 32
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	g = *(*int32)(unsafe.Add(a, uint32(z)+12))
	h = g << 1
	i = b + h
	n = l0 + 12
	if n == 0 {
		goto e
	}
	if f == 0 {
		goto e
	}
	if f != g*3 {
		goto b
	}
	if f == 0 {
		goto c
	}
	base.MemoryCopy(m, b, n, f)
c:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+152))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, c, i, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(e)+144))
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	o = *(*int32)(unsafe.Add(a, uint32(e)+148))
	K = *(*int32)(unsafe.Add(a, uint32(o)+36))
	m.T0[K].(func(*base.Module, int32))(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+20))
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	m.T0[O].(func(*base.Module, int32, int32))(m, d, N-1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = 1
	Q = *(*int32)(unsafe.Add(a, uint32(j)+24))
	R = *(*int32)(unsafe.Add(a, uint32(e)+144))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	T = *(*int32)(unsafe.Add(a, uint32(b)+144))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = Fn17897(m, c, e, 0, Q, e+S<<(uint(p)%32), d, b+U*3, J)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	q = p
j:
	m.G0 = d + 32
	if q == 0 {
		goto d
	}
	Fn17895(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = b
	goto i
d:
	Fn17895(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn17900(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto h
b:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = k
	Fn15844(m, b, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	q = k
	goto j
e:
	A = Fn16289(m, l, b, h, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A <= 0 {
		goto b
	}
	C = Fn16293(m, l, i, g, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C <= 0 {
		goto b
	}
	goto c
	goto c
}
func Fn19165(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, i, l, g, e, n, o, p, q, j, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, h, f, Y, Z, aa int32
	var ab, k, ac, c, ad int32
	b = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == b {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	if l != 1 {
		return 0
	}
b:
	g = b
c:
	e = d + g
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e+28))))
	if n != 0 {
		c = b
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e+29))))
	if o != 0 {
		c = b
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e+30))))
	if p != 0 {
		c = b
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e+31))))
	if q != 0 {
		c = b
		goto a
	}
	j = g + 4
	if j != 32 {
		g = j
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	if r != 0 {
		c = b
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+61)))
	if s != 0 {
		c = b
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	if t != 0 {
		c = b
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+63)))
	if u != 0 {
		c = b
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	if v != 0 {
		c = b
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+65)))
	if w != 0 {
		c = b
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+66)))
	if x != 0 {
		c = b
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+67)))
	if y != 0 {
		c = b
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+68)))
	if z != 0 {
		c = b
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if A != 0 {
		c = b
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+70)))
	if B != 0 {
		c = b
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+71)))
	if C != 0 {
		c = b
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	if D != 0 {
		c = b
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+73)))
	if E != 0 {
		c = b
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+74)))
	if F != 0 {
		c = b
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+75)))
	if G != 0 {
		c = b
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+76)))
	if H != 0 {
		c = b
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+77)))
	if I != 0 {
		c = b
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+78)))
	if J != 0 {
		c = b
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+79)))
	if K != 0 {
		c = b
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	if L != 0 {
		c = b
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+81)))
	if N != 0 {
		c = b
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+82)))
	if O != 0 {
		c = b
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	if P != 0 {
		c = b
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if Q != 0 {
		c = b
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+85)))
	if R != 0 {
		c = b
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+86)))
	if S != 0 {
		c = b
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if T != 0 {
		c = b
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+88)))
	if U != 0 {
		c = b
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+89)))
	if V != 0 {
		c = b
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+90)))
	if W != 0 {
		c = b
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+91)))
	if X != 0 {
		c = b
		goto a
	}
	h = 0
d:
	f = d + h
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f+96))))
	if Y != 0 {
		c = b
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f+97))))
	if Z != 0 {
		c = b
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f+98))))
	if aa != 0 {
		c = b
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f+99))))
	if ab != 0 {
		c = b
		goto a
	}
	k = h + 4
	if k != 48 {
		h = k
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+92))
	c = base.B2i32(ac == 0)
a:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad == 0 {
	}
e:
	return c
	goto e
}
func Fn19802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, q, e, r, s, t, u, v, i, w, x, y, z, j, A, g int32
	var B, C, D, E, d, F, G, H, k, I, J, K, L, N, O, P int32
	var Q, R, h, S, T, U, l, V, W, X, Y, Z, aa, ab, c, ac int32
	var ad, f int32
	var n, o, p int64
	b = 0
	q = m.G0
	e = q + -64
	m.G0 = e
	r = Fn19803(m, l0, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		f = b
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if x == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = Fn15015(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	J = Fn15022(m, d, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		c = b
		goto b
	}
	L = Fn15023(m, d, E, D)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		c = b
		goto b
	}
	O = Fn15023(m, d, C, B)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		c = b
		goto b
	}
	Q = Fn15025(m, d, e, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		c = b
		goto b
	}
	h = Fn15111(m, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if h <= 0 {
		c = b
		goto b
	}
	if uint32(l2) <= uint32(h) {
		goto h
	}
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8988793, 82, 8777756)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 57, 202, l, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = b
b:
	Fn15844(m, e, 64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15016(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = c
c:
	m.G0 = e - -64
	return f
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8988793, 214, 8778131)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 130, i, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = b
	goto c
f:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8988793, 219, 8778131)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 131, j, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = b
	goto c
g:
	Fn14959(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn14960(m, 8988793, 69, 8777756)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 57, 524294, k, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = b
	goto b
d:
	if l2 != 0 {
		goto i
	}
j:
	c = 1
	goto b
k:
	o = n - 1
l:
	W = Fn15022(m, d, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		c = b
		goto b
	}
	Y = Fn15023(m, d, e, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		c = b
		goto b
	}
	aa = Fn15025(m, d, e, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		c = b
		goto b
	}
	p = o - 1
	if p != 0 {
		o = p
		goto l
	}
	goto d
h:
	if uint64(n) < 2 {
		goto d
	}
	goto k
i:
	base.MemoryCopy(m, l1, e, l2)
	goto j
}
func Fn20025(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, e, b, c, i, j, r, s, t, k, u, l, v, w, x, y int32
	var z, h, A, B, f, C, D, E, F, n, o, G, p, q, H, I int32
	var d int32
	g = 0
	e = m.G0
	b = e + -64
	m.G0 = b
	if l0 != 0 {
		goto c
	}
	i = 8467821
d:
	j = 21
	Fn19851(m, j, i, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 95345
	*(*int32)(unsafe.Add(a, uint32(b))) = 8796037
	Fn19851(m, 21, 9005116, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = j
b:
	m.G0 = b - -64
	return d
e:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+151)))
	if t != 1 {
		goto f
	}
	z = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	if uint32(z) <= uint32(l1) {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	f = B + l1*40
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if C&144 == 0 {
		goto h
	}
i:
	Fn19982(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = F
j:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = o
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(G)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if p == o {
		d = g
		goto b
	}
	if 30 < uint32(l1) {
		goto k
	}
	q = int32(1) << (uint(l1) % 32)
l:
	if p&q == 0 {
		d = g
		goto b
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+152)))
	I = H&65532 | 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+152)) = uint16(I)
	d = g
	goto b
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto e
	}
	i = 8467776
	goto d
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 95349
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8796037
	k = 21
	Fn19851(m, k, 9005116, e+-16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = 21
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l
	Fn19925(m, c, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	Fn19851(m, 21, 9005397, e+-32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95353
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8796037
	Fn19851(m, 21, 9005116, e+-48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = k
	goto b
g:
	h = 25
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	Fn19925(m, c, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = h
	goto b
h:
	D = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if D == 0 {
		n = c
		goto j
	}
	goto i
k:
	q = -2147483648
	goto l
}
func Fn20050(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, n, x, i, y int64
	var o, b, g, z, A, B, C, r, D, s, E, t, u, h, F, v int32
	var d, G, H, I, J, K, L, N, j, w, e, c, O, P, Q, R int32
	var k, S, T, U, p, l, V, f int32
	q = int64(*(*int32)(unsafe.Add(a, uint32(l0)+112)))
	if q == 0 {
		goto g
	}
	n = q << 1
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	x = int64(*(*int32)(unsafe.Add(a, uint32(b)+140)))
	if x < n {
		goto i
	}
	i = n * 20
	d = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if d == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(I) <= uint32(d) {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(J) <= uint32(d) {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(d) < uint32(K) {
		goto c
	}
	y = int64(*(*uint16)(unsafe.Add(a, uint32(b)+310)))
	if uint64(i) <= uint64(y) {
		e = b
		c = d
		goto e
	}
c:
	L = Fn19877(m, b, d, i)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	j = L
l:
	if j == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if w == 0 {
		k = j
		goto d
	}
	e = w
	c = j
e:
	O = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if uint32(O) <= uint32(c) {
		k = c
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+348))
	if uint32(P) <= uint32(c) {
		p = c
		l = 128
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+352))
	if uint32(c) < uint32(Q) {
		k = c
		goto d
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(e)+310)))
	p = c
	l = R
f:
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = p
	V = base.I32_div_u_s(l, int32(20))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = V
	f = 0
a:
	return f
g:
	n = 51
	goto h
i:
	g = 7
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if z != 0 {
		f = g
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if A != 0 {
		f = g
		goto a
	}
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(B)
	C = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if 0 < C {
		goto n
	}
o:
	r = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(r)
	D = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = D + 1
	s = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if s == r {
		f = g
		goto a
	}
	Fn19917(m, s, 8397341, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 7
	u = *(*int32)(unsafe.Add(a, uint32(t)+168))
	if u == 0 {
		f = g
		goto a
	}
	h = u
p:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 7
	F = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = F + 1
	v = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if v != 0 {
		h = v
		goto p
	}
	f = g
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 1
	goto o
b:
	return 0
d:
	S = *(*int32)(unsafe.Add(a, _consts[84]))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	p = k
	l = T
	goto f
j:
	G = Fn19876(m, b, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	j = G
	goto l
k:
	if 129 <= uint64(i) {
		goto c
	}
	e = b
	c = d
	goto e
m:
	return 7
}
func Fn20056(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, e, h, f, b, o, p, q, c, r, s, t, u, v, w, x int32
	var y, g, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, d, i, j, k int32
	var l int64
	_, _ = K, N
	n = m.G0
	e = n - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	f = h<<2 + 8
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if o <= h+3 {
		goto f
	}
g:
	l = base.I64_extend_i32_u(f)
	c = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if c == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(t) <= uint32(c) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(u) <= uint32(c) {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(c) < uint32(v) {
		goto c
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b)+310)))
	if uint32(f) <= uint32(w) {
		d = c
		goto d
	}
c:
	x = Fn19877(m, b, c, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = x
j:
	if g != 0 {
		d = g
		goto d
	}
	if l2 == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(z) <= uint32(l2) {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(A) <= uint32(l2) {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(l2) < uint32(C) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l2
b:
	m.G0 = e + 16
	return
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	Fn19917(m, l0, 8566175, e)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto g
	}
a:
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	j = i + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = j
	k = 2
	*(*int32)(unsafe.Add(a, uint32(d+i<<(uint(k)%32)))) = l2
	*(*int32)(unsafe.Add(a, uint32(d+j<<(uint(k)%32)))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = d
	goto b
h:
	r = Fn19876(m, b, l)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = r
	goto j
i:
	if 129 <= uint32(f) {
		goto c
	}
	d = c
	goto d
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if E != 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, _consts[85]))
	if G != 0 {
		goto m
	}
n:
	P = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[P].(func(*base.Module, int32))(m, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l2
	goto b
l:
	Fn19856(m, b, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
m:
	H = *(*int32)(unsafe.Add(a, _consts[84]))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 25702016
	L = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = L - I
	N = 25702052
	O = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = O - 1
	goto n
}
func Fn20196(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, d, i, j, k, l, n, o, p, q, f, r, s, t int32
	var u, v, w, x, y, g, z, c int32
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(i)
	if 10 <= uint32(l1) {
		goto c
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(s)
	t = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(t)
	switch l1 - 2 {
	case 0:
		goto d
	default:
	case 3:
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 14070
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 14072
	y = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75306
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8645452
	g = 11
	Fn19851(m, g, 9005116, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 32
	return c
c:
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(j)
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(k)
	switch l1 - 10 {
	case 0:
		goto f
	default:
	case 3:
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 14070
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 14071
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 75282
	*(*int32)(unsafe.Add(a, uint32(b))) = 8645452
	f = 11
	Fn19851(m, f, 9005116, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = f
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 14070
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 14071
	o = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(d)+26))
	*(*int32)(unsafe.Add(a, uint32(l0)+14)) = p
	c = e
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 14035
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 14036
	l = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(d)+30))
	*(*int32)(unsafe.Add(a, uint32(l0)+14)) = n
	c = e
	goto a
b:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 14073
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 14074
	w = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(d)+30))
	*(*int32)(unsafe.Add(a, uint32(l0)+14)) = x
	c = e
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 14070
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 14072
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(d)+26))
	*(*int32)(unsafe.Add(a, uint32(l0)+14)) = v
	c = e
	goto a
}
func Fn20297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, I, J, t, e, i, j, K, u, v, c, f, L, N, O, P int32
	var Q, R, w, S, T, U, V, W, X, k, x, y, z, Y, g, l int32
	var A, p, q, B, C, D, r, E, s, d, h, Z, aa, ab, ac, ad int32
	var ae, F, af, ag, ah, ai, aj, ak, n, al, G, b, H, am int32
	o = 0
	I = m.G0
	m.G0 = I - 32
	J = m.G0
	if J < o {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	e = t - l3
	if e <= 0 {
		goto i
	}
	if l4 <= e {
		goto j
	}
	z = Fn20297(m, l0, l1+e, l2, t, l4-e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if z != 0 {
		b = z
		goto a
	}
	g = e
k:
	l = 0
	A = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if g == l {
		s = l
		goto c
	}
	p = l1
	q = A + l3
	B = g
l:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if C == D {
		goto m
	}
	s = C - D
c:
	if s == 0 {
		b = l
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if Z&4 == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(aa) < uint32(ab) {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if ac == 0 {
		G = A
		goto n
	}
	ad = Fn19946(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	n = ad
e:
	if n != 0 {
		b = n
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	G = al
n:
	if g != 0 {
		goto o
	}
p:
	b = 0
a:
	H = b
q:
	am = m.G0
	m.G0 = am + 32
	return H
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if l4 <= 0 {
		b = o
		goto a
	}
	i = l1
	j = l4
r:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if K == 0 {
		goto s
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if L&4 == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+28))
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(N) < uint32(O) {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if P == 0 {
		goto t
	}
	Q = Fn19946(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	k = Q
g:
	if k != 0 {
		b = k
		goto a
	}
t:
	x = 0
	if j == x {
		b = x
		goto a
	}
	y = 0
	base.MemoryFill(m, i, y, j)
	H = y
	goto q
s:
	u = 1
	v = j - u
	if v != 0 {
		i = i + u
		j = v
		goto r
	}
	b = o
	goto a
f:
	w = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if w != 0 {
		b = w
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+156))
	T = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if uint32(T) < uint32(S) {
		goto u
	}
	W = Fn19948(m, c)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		k = W
		goto g
	}
b:
	return 0
u:
	U = Fn19947(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	k = U
	goto g
j:
	g = l4
	goto k
m:
	r = 1
	E = B - r
	if E != 0 {
		p = p + r
		q = q + r
		B = E
		goto l
	}
	s = l
	goto c
d:
	F = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if F != 0 {
		b = F
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+156))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if uint32(ag) < uint32(af) {
		goto v
	}
	aj = Fn19948(m, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	n = aj
	goto e
v:
	ah = Fn19947(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	n = ah
	goto e
o:
	base.MemoryCopy(m, l1, l3+G, g)
	goto p
}
func Fn20566(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, j, w, g, r, h, x, e, k, l, s, c, y, z, A, B int32
	var t, C, D, n, o, E, f, F, b, G, H, I, p, J, i, u int32
	var K, L, v int32
	var d int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if j != 0 {
		goto d
	}
	g = 0
e:
	r = 1
	h = Fn20567(m, q, g+r, r)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	if g <= 0 {
		goto c
	}
	e = j + 16
	k = h + 20
	l = 0
f:
	s = e - 8
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if y&2 != 0 {
		goto g
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(e+4))))
	t = Fn20568(m, l0, l1, B-1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if t == 0 {
		goto h
	}
	n = t
i:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		goto j
	}
	E = Fn27955(m, o)
	a = m.M
	f = E & 1073741823
	if f == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn19876(m, F, base.I64_extend_i32_u(f+53))
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b == 0 {
		goto l
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	H = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(H)
	I = 114
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(I)
	p = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if f != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(f+p))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8704
	i = b
b:
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	u = n
o:
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	K = *(*int32)(unsafe.Add(a, uint32(h)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(K+l))) = uint8(L)
	v = l + 1
	if g != v {
		e = e + 16
		k = k + 4
		l = v
		goto f
	}
c:
	return h
d:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	g = w
	goto e
a:
	return 0
g:
	z = Fn20086(m, l0, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	u = z
	goto o
h:
	D = *(*int32)(unsafe.Add(a, uint32(q)+8))
	n = D
	goto i
j:
	i = c
	goto b
k:
	i = c
	goto b
l:
	i = c
	goto b
m:
	base.MemoryCopy(m, p, o, f)
	goto n
}
func Fn20567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, h, d, w, x, y, z, k, A, l, B, n, o, e, C, p int32
	var i, c, D, E, q, f, F, G, H, I, r, J, s, K, t, u int32
	var g, L, v, b int32
	j = l1
	h = j + l2
	if 65536 <= h {
		goto c
	}
	i = h * 5
	c = Fn19876(m, l0, base.I64_extend_i32_u(i+20))
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if c != 0 {
		goto d
	}
	f = 0
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if F != 0 {
		b = f
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if G != 0 {
		b = f
		goto a
	}
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+87)) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if 0 < I {
		goto e
	}
f:
	r = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(r)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = J + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if s == r {
		b = f
		goto a
	}
	Fn19917(m, s, 8397341, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 7
	u = *(*int32)(unsafe.Add(a, uint32(t)+168))
	if u == 0 {
		b = f
		goto a
	}
	g = u
g:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 7
	L = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = L + 1
	v = *(*int32)(unsafe.Add(a, uint32(g)+168))
	if v != 0 {
		g = v
		goto g
	}
	b = f
a:
	return b
c:
	d = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if w != 0 {
		b = d
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if x != 0 {
		b = d
		goto a
	}
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+87)) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if 0 < z {
		goto h
	}
i:
	k = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(k)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = A + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if l == k {
		b = d
		goto a
	}
	Fn19917(m, l, 8397341, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 7
	o = *(*int32)(unsafe.Add(a, uint32(n)+168))
	if o == 0 {
		b = d
		goto a
	}
	e = o
j:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 7
	C = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = C + 1
	p = *(*int32)(unsafe.Add(a, uint32(e)+168))
	if p != 0 {
		e = p
		goto j
	}
	b = d
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 1
	goto i
b:
	return 0
d:
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(E)
	q = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q + h<<2
	if i == 0 {
		b = c
		goto a
	}
	base.MemoryFill(m, q, int32(0), i)
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 1
	goto f
}
func Fn20664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, o, p, q, b, e, f, r, s, g, j, t, u, v, k, w int32
	var x, y, h, z, A, B, C, c, d, l, D, E, F, i, G int32
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto f
	}
	p = Fn20651(m, l0, l1, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if p != 0 {
		goto g
	}
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	i = base.B2i32(F != 122)
d:
	G = m.G0
	m.G0 = G + 32
	return i
f:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
g:
	b = l1
	e = l4
i:
	f = 0
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch r - 19 {
	case 0, 96:
		goto j
	default:
		c = f
	case 30:
		goto k
	case 31:
		goto l
	case 34, 35, 36, 37, 38, 39, 85, 86, 87, 88, 89, 93:
		goto m
	case 84, 90, 91, 92:
		h = e
		goto e
	case 95, 154, 155, 162:
		d = e
		goto a
	case 156:
		goto n
	}
b:
	i = c
	goto d
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = Fn20651(m, l0, l, l2, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if D != 0 {
		b = l
		e = d
		goto i
	}
	goto h
j:
	d = 1
	goto a
n:
	if e != 0 {
		c = f
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if C == 45 {
		d = 1
		goto a
	}
	c = f
	goto b
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = Fn20664(m, l0, z, l2, l3, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if A == 0 {
		d = h
		goto a
	}
	i = 1
	goto d
m:
	h = 1
	goto e
k:
	if e != 0 {
		c = f
		goto b
	}
	g = 1
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	u = Fn20664(m, l0, t, l2, l3, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	if u != 0 {
		c = g
		goto b
	}
	k = 1
	w = *(*int32)(unsafe.Add(a, uint32(j)+24))
	x = Fn20664(m, l0, w, l2, l3, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if x == 0 {
		d = k
		goto a
	}
	c = g
	goto b
l:
	if e == 0 {
		goto o
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if s&16 != 0 {
		c = f
		goto b
	}
	d = 1
	goto a
o:
	d = 1
	goto a
}
func Fn20696(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, ai, aj, g, c, i, ak, b, al, p, am, E, u, F, v, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, G int32
	var aD, w, aE, aF, q, H, I, r, J, x, K, L, N, y, aG, aH int32
	var h, d, j, aI, O, P, Q, s, R, z, S, T, aJ, aK, U, V int32
	var W, A, B, X, Y, Z, aa, k, l, e, aL, ab, ac, ad, C, D int32
	var ae, af, ag, ah, n, o, f, aM int32
	t = 0
	ai = m.G0
	m.G0 = ai - 32
	aj = m.G0
	if aj < t {
		goto m
	}
	if l0 == 0 {
		goto n
	}
	g = l0
	c = t
	i = t
g:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch ak - 36 {
	case 0, 103, 132, 134, 141, 142:
		goto o
	default:
	case 76:
		goto p
	case 78, 137, 143:
		goto q
	case 82:
		goto r
	case 86:
		n = c
		o = i
		goto c
	case 119:
		goto s
	case 121, 133, 136:
		goto t
	case 122:
		goto u
	}
	n = c
	o = 1
c:
	f = n | o
a:
	aM = m.G0
	m.G0 = aM + 32
	return f
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f = 0
	goto a
t:
	f = c | 7
	goto a
p:
	f = c | 6
	goto a
s:
	f = c | 4
	goto a
r:
	f = c | 2
	goto a
q:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ah != 0 {
		g = ah
		goto g
	}
	n = c
	o = i
	goto c
u:
	r = *(*int32)(unsafe.Add(a, uint32(g)+20))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 2 <= J {
		goto v
	}
	C = i
	D = J
w:
	if D&1 == 0 {
		n = c
		o = C
		goto c
	}
	ae = c | C
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(r+D<<4-8)))
	if ag != 0 {
		g = ag
		c = ae
		i = af
		goto g
	}
	n = ae
	o = af
	goto c
o:
	b = g
d:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	p = al
x:
	switch p - 139 {
	case 0:
		goto y
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto f
	case 29:
		goto z
	case 31:
		goto A
	case 33:
		goto B
	case 38:
		goto h
	case 39:
		goto C
	default:
	}
	if p == 36 {
		goto D
	}
f:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+5)))
	if aB&1056 != 0 {
		goto E
	}
	if p == 176 {
		goto F
	}
G:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	w = aD
i:
	q = base.I32_extend8_s(w)
j:
	if q == 66 {
		goto H
	}
	H = 7
I:
	if 66 < q {
		goto J
	}
	I = H
K:
	f = I | c
	goto a
D:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aF = Fn20414(m, aE, 0)
	a = m.M
	q = base.I32_extend8_s(aF)
	goto j
h:
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(az+8)))
	b = aA
	goto d
B:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ay != 88 {
		goto f
	}
	goto h
C:
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at)+20))
	av = *(*int32)(unsafe.Add(a, uint32(au)+20))
	aw = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	ax = *(*int32)(unsafe.Add(a, uint32(av+aw<<4+8)))
	b = ax
	goto d
y:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	as = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	b = as
	goto d
k:
	F = 68
	v = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	if v < 0 {
		w = F
		goto i
	}
	an = int32(*(*int16)(unsafe.Add(a, uint32(u)+34)))
	if an <= v {
		w = F
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+v*12)+5)))
	q = base.I32_extend8_s(ap)
	goto j
A:
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if E == 0 {
		goto f
	}
	u = E
	goto k
z:
	am = *(*int32)(unsafe.Add(a, uint32(b)+44))
	u = am
	goto k
E:
	aC = *(*int32)(unsafe.Add(a, uint32(b+12)))
	b = aC
	goto d
F:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if G != 176 {
		p = G
		goto x
	}
	goto G
H:
	H = 6
	goto I
J:
	I = 5
	goto K
v:
	x = r + 24
	K = i
	L = 1
L:
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	y = 0
	aG = m.G0
	m.G0 = aG - 32
	aH = m.G0
	if aH < y {
		goto M
	}
	if N == 0 {
		goto N
	}
	h = N
	d = y
	j = y
l:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch aI - 36 {
	case 0, 103, 132, 134, 141, 142:
		goto O
	default:
	case 76:
		goto P
	case 78, 137, 143:
		goto Q
	case 82:
		goto R
	case 86:
		k = d
		l = j
		goto e
	case 119:
		goto S
	case 121, 133, 136:
		goto T
	case 122:
		goto U
	}
	k = d
	l = 1
e:
	e = k | l
b:
	aL = m.G0
	m.G0 = aL + 32
	ab = e | K
	ac = L + 2
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if ac < ad {
		x = x + 32
		K = ab
		L = ac
		goto L
	}
	C = ab
	D = ad
	goto w
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	e = 0
	goto b
T:
	e = d | 7
	goto b
P:
	e = d | 6
	goto b
S:
	e = d | 4
	goto b
R:
	e = d | 2
	goto b
Q:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aa != 0 {
		h = aa
		goto l
	}
	k = d
	l = j
	goto e
U:
	s = *(*int32)(unsafe.Add(a, uint32(h)+20))
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if 2 <= R {
		goto V
	}
	A = j
	B = R
W:
	if B&1 == 0 {
		k = d
		l = A
		goto e
	}
	X = d | A
	Y = 0
	Z = *(*int32)(unsafe.Add(a, uint32(s+B<<4-8)))
	if Z != 0 {
		h = Z
		d = X
		j = Y
		goto l
	}
	k = X
	l = Y
	goto e
O:
	O = Fn20571(m, h)
	a = m.M
	if O == 66 {
		goto X
	}
	P = 7
Y:
	if 66 < O {
		goto Z
	}
	Q = P
aa:
	e = Q | d
	goto b
X:
	P = 6
	goto Y
Z:
	Q = 5
	goto aa
V:
	z = s + 24
	S = j
	T = 1
ab:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	aK = Fn20696(m, aJ)
	a = m.M
	U = aK | S
	V = T + 2
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if V < W {
		z = z + 32
		S = U
		T = V
		goto ab
	}
	A = U
	B = W
	goto W
}
func Fn20807(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, q, r, d, e, s int64
	var b, c, t, u, v, o, g, w, x, y, z, p, A, B, C, i int32
	var D, E, F, k, G, H, I, J, h, K, L, N, O int32
	var l, P, Q, f, j float64
	_, _ = z, B
	n = 0
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c&63)+uint32(_consts[89]))))
	switch t - 1 {
	case 0:
		goto e
	default:
	case 4:
		goto f
	}
	if c&8 != 0 {
		goto g
	}
	if c&36 != 0 {
		goto h
	}
	if c&18 == 0 {
		f = float64(0)
		goto c
	}
	Q = Fn19869(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = Q
c:
	if base.F64_lt(f, float64(0)) != 0 {
		goto i
	}
	j = f
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if K&144 != 0 {
		goto k
	}
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(N)
l:
	if base.F64_eq(j, j) != 0 {
		goto m
	}
n:
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if G&144 != 0 {
		goto o
	}
	I = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(I)
	return
e:
	if c&36 != 0 {
		goto p
	}
	if c&8 != 0 {
		goto q
	}
	if c&18 == 0 {
		e = n
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u == 0 {
		e = n
		goto b
	}
	v = m.G0
	o = 16
	g = v - o
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	z = Fn20042(m, w, g+8, x, y)
	a = m.M
	r = *(*int64)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + o
	d = r
d:
	if 0 <= d {
		e = d
		goto b
	}
	if d != int64(-9223372036854775807-1) {
		goto r
	}
s:
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = Fn19921(m, A, 8424091, -1, p, -1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if D&144 != 0 {
		goto t
	}
	F = 4
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(F)
	*(*int64)(unsafe.Add(a, uint32(i))) = e
	return
r:
	e = 0 - d
	goto b
p:
	q = *(*int64)(unsafe.Add(a, uint32(b)))
	d = q
	goto d
q:
	l = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_lt(l, float64(-9.223372036854775e+18)) != 0 {
		goto s
	}
	if base.F64_gt(l, float64(9.223372036854775e+18)) != 0 {
		e = 9223372036854775807
		goto b
	}
	d = base.I64_trunc_sat_f64_s(l)
	goto d
a:
	return
t:
	Fn19920(m, i, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
o:
	Fn19922(m, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
g:
	P = *(*float64)(unsafe.Add(a, uint32(b)))
	f = P
	goto c
h:
	s = *(*int64)(unsafe.Add(a, uint32(b)))
	f = base.F64_convert_i64_s(s)
	goto c
i:
	j = base.F64_neg(f)
	goto j
k:
	Fn19922(m, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto l
m:
	O = 8
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(O)
	*(*float64)(unsafe.Add(a, uint32(h))) = j
	goto n
}
func Fn20811(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, n, B, c, f, C, D, o, E, F, G, b, p, H, I, J int32
	var d, K, L, e, q, g, r, s, t, N, j, O, u, P, k, Q int32
	var l, v, w, h, x, y, R, S, i, T, U int32
	var z, V int64
	_ = I
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = Fn19983(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if f&2 == 0 {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if C != 1 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = D
b:
	z = base.I64_extend_i32_s(b) << 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(p)+20))
	V = int64(*(*int32)(unsafe.Add(a, uint32(H)+120)))
	if V <= z {
		goto f
	}
	d = Fn19863(m, z|1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
	Fn19997(m, l0)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		return
	}
a:
	return
d:
	if f&16 != 0 {
		goto h
	}
	if f&1 != 0 {
		b = 0
		goto b
	}
	F = Fn19987(m, c, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = F
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f&1024 == 0 {
		b = o
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	b = E + o
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	I = Fn19921(m, p, 8765921, -1, 1, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
c:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(T)
	Fn20004(m, l0, d, base.I64_extend_i32_s(i-d), 14029, 16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return
e:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(y&15)+uint32(_consts[90]))))
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>4))+uint32(_consts[90]))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(S)
	i = h + 2
	goto c
i:
	e = d
	q = b & 2147483646
	g = n
j:
	r = 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	t = 15
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s&t)+uint32(_consts[90]))))
	*(*uint8)(unsafe.Add(a, uint32(e+r))) = uint8(N)
	j = 4
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(j)%32)))+uint32(_consts[90]))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(O)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g+r))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u&t)+uint32(_consts[90]))))
	*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(P)
	k = 2
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(j)%32)))+uint32(_consts[90]))))
	*(*uint8)(unsafe.Add(a, uint32(e+k))) = uint8(Q)
	l = e + j
	v = g + k
	w = q - k
	if w != 0 {
		e = l
		q = w
		g = v
		goto j
	}
	if b&1 == 0 {
		i = l
		goto c
	}
	h = l
	x = v
	goto e
g:
	if b <= 0 {
		i = d
		goto c
	}
	if b != 1 {
		goto i
	}
	h = d
	x = n
	goto e
}
func Fn21057(m *base.Module, l0 int32) int64 {
	a := m.M
	var c, v, g, w, n, d, j int64
	var x, h, y, i, o, z, A, e, B, p, C, D, q, r, E, s int32
	var F, G, H, I, J, K, L, N, O, P, Q, R, t, S, T, U int32
	var V, b, k, W, u, X, l, Y, Z, aa, ab, ac, f int32
	_, _ = J, L
	c = 0
	x = m.G0
	h = x - 16
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if y != 0 {
		j = c
		goto c
	}
	i = l0 + 88
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if o == 0 {
		goto f
	}
	t = o
g:
	S = Fn19905(m, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 100 {
		goto h
	}
	g = c
i:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if b == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 0 < w {
		goto k
	}
l:
	u = Fn19915(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(Y)
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	Z = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(Z)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	if u == l {
		goto m
	}
d:
	ab = Fn19916(m, k, u)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	f = ab
	d = g
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = f
	j = d
c:
	m.G0 = h + 16
	return j
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	e = Fn19881(m, 8668632, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if p == 0 {
		goto n
	}
	if e != 0 {
		goto e
	}
	f = p
	d = c
	goto b
a:
	return 0
e:
	F = *(*int32)(unsafe.Add(a, _consts[85]))
	if F != 0 {
		goto o
	}
p:
	O = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[O].(func(*base.Module, int32))(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if Q != 0 {
		j = c
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	t = R
	goto g
q:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	q = 0
	r = Fn19904(m, D, e, -1, 133, q, i, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if r == 1 {
		goto r
	}
	s = r
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = s
	goto e
n:
	if e != 0 {
		goto q
	}
	f = 7
	d = c
	goto b
r:
	s = 11
	goto s
o:
	G = *(*int32)(unsafe.Add(a, _consts[84]))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 25702016
	K = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = K - H
	L = 25702052
	N = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = N - 1
	goto p
h:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	v = Fn19906(m, U, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = v
	goto i
j:
	f = 0
	d = g
	goto b
k:
	Fn19914(m, k, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto l
m:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if aa == 0 {
		f = 0
		d = g
		goto b
	}
	goto d
	goto d
}
func Fn21402(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ar, b, as, at, I, au, av, aw, ax, ay, J, az, g, aA, aB, aC int32
	var aD, K, c, L, N, O, h, i, P, j, k, l, Q, R, n, S int32
	var aE, T, d, U, V, W, o, p, X, q, r, s, Y, Z, t, aa int32
	var u, aF, aG, ab, e, ac, ad, ae, v, w, af, x, y, z, ag, ah int32
	var A, ai, aH, aj, f, ak, al, am, B, C, an, D, E, F, ao, ap int32
	var G, aq, aI, aJ, H, aK, aL, aM int32
	ar = m.G0
	b = ar - 32
	m.G0 = b
	if l0 == 0 {
		goto d
	}
	if l1 == 0 {
		goto d
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if as&2 == 0 {
		goto d
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if at&8 == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if I != 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, _consts[91]))
	if aw <= 0 {
		goto c
	}
l:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	if ax != 0 {
		goto m
	}
	J = 9355702
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	Fn21455(m, l1, 8525311, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if g == 0 {
		goto e
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aA&32 == 0 {
		goto e
	}
	Fn21430(m, g, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
e:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	aD = aC | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(aD)
	K = b + 20
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = l0
	c = b + 20
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O != 0 {
		goto o
	}
p:
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if uint32(P) <= uint32(i) {
		goto f
	}
	j = N + i<<2
	k = i
q:
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	if l != 0 {
		goto r
	}
	Q = k + 1
	if P != Q {
		j = j + 4
		k = Q
		goto q
	}
f:
	R = 0
s:
	n = R
t:
	if n == 0 {
		goto b
	}
	S = n
u:
	aE = *(*int32)(unsafe.Add(a, uint32(S)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aE)))
	if T == 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if aa == 0 {
		goto b
	}
	u = aa
w:
	Fn21403(m, l0, u)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn21404(m, l0, l1, u, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ab = b + 20
	*(*int64)(unsafe.Add(a, uint32(ab)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ab))) = l0
	e = b + 20
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ae != 0 {
		goto x
	}
y:
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if uint32(af) <= uint32(w) {
		goto g
	}
	x = ad + w<<2
	y = w
z:
	z = *(*int32)(unsafe.Add(a, uint32(x)))
	if z != 0 {
		goto A
	}
	ag = y + 1
	if af != ag {
		x = x + 4
		y = ag
		goto z
	}
g:
	ah = 0
B:
	A = ah
C:
	if A == 0 {
		goto b
	}
	ai = A
D:
	aH = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aj == 0 {
		goto E
	}
	aq = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if aq != 0 {
		u = aq
		goto w
	}
b:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	aJ = aI & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(aJ)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if H == 0 {
		goto h
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if aK&32 == 0 {
		goto h
	}
	Fn21432(m, H, l1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
h:
	Fn21485(m, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
d:
	m.G0 = b + 32
	return
k:
	au = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if au <= 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, _consts[91]))
	if 0 < av {
		goto l
	}
	goto c
m:
	J = 9293421
	goto n
a:
	return
o:
	h = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	if h != 0 {
		R = h
		goto s
	}
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k + 1
	n = l
	goto t
v:
	d = b + 20
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if W != 0 {
		goto F
	}
G:
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if uint32(X) <= uint32(p) {
		goto i
	}
	q = V + p<<2
	r = p
H:
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	if s != 0 {
		goto I
	}
	Y = r + 1
	if X != Y {
		q = q + 4
		r = Y
		goto H
	}
i:
	Z = 0
J:
	t = Z
K:
	if t != 0 {
		S = t
		goto u
	}
	goto b
F:
	o = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	if o != 0 {
		Z = o
		goto J
	}
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r + 1
	t = s
	goto K
x:
	v = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	if v != 0 {
		ah = v
		goto B
	}
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y + 1
	A = z
	goto C
E:
	f = b + 20
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if am != 0 {
		goto L
	}
M:
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if uint32(an) <= uint32(C) {
		goto j
	}
	D = al + C<<2
	E = C
N:
	F = *(*int32)(unsafe.Add(a, uint32(D)))
	if F != 0 {
		goto O
	}
	ao = E + 1
	if an != ao {
		D = D + 4
		E = ao
		goto N
	}
j:
	ap = 0
P:
	G = ap
Q:
	if G != 0 {
		ai = G
		goto D
	}
	goto b
L:
	B = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	if B != 0 {
		ap = B
		goto P
	}
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = E + 1
	G = F
	goto Q
}
func Fn21476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, g, u, h, v, c, j, k, d, i, l, n, w, x, e, b int32
	var f, p, q, y, z, A, r, s, o, B, C int32
	if l1 == 0 {
		goto d
	}
	g = l1
e:
	u = *(*int32)(unsafe.Add(a, _consts[92]))
	h = m.T0[u].(func(*base.Module, int32) int32)(m, g+1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	if g != 0 {
		goto g
	}
	o = h
h:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(B)
	if l3 != 0 {
		goto i
	}
j:
	return 0
d:
	t = Fn27955(m, l0)
	a = m.M
	g = t
	goto e
b:
	return 0
f:
	return 27
g:
	c = l0
	j = g
	k = h
k:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	i = -1
	if uint32(j) < 3 {
		goto l
	}
	if d&255 != 37 {
		goto m
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((l-48)&255) < 10 {
		goto c
	}
	switch l - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto c
	default:
		e = 1
		b = d
		f = i
	}
a:
	p = b & 255
	if base.B2i32(l4 == 3)&base.B2i32(uint32(p) < 32) == 0 {
		goto n
	}
o:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[z].(func(*base.Module, int32))(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	return 3
p:
	o = r
	goto h
l:
	e = 1
	b = d
	f = i
	goto a
m:
	e = 1
	b = d
	f = i
	goto a
c:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((n-48)&255) < 10 {
		goto q
	}
	switch n - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		e = 1
		b = d
		f = i
		goto a
	}
q:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[94]))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[94]))))
	e = 3
	b = w&15 | x<<4
	f = -3
	goto a
r:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(b)
	r = k + 1
	s = j + f
	if s != 0 {
		c = c + e
		j = s
		k = r
		goto k
	}
	goto p
n:
	q = 0
	if base.B2i32(p == q)&base.B2i32(l4 == 4) == q {
		goto r
	}
	goto o
i:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = o - C
	goto j
}
func Fn21563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ax, o, b, ay, p, q, h, az, r, d, i, e, s, t, u, aA int32
	var v, w, aB, j, x, y, k, aC, aD, z, A, aE, B, C, aF, l int32
	var D, E, aG, aH, F, G, c, H, aI, f, n, I, J, K, L, aJ int32
	var g, N, O, aK, P, Q, R, aL, aM, aN, S, T, U, V, W, aO int32
	var aP, aQ, X, aR, Y, Z, aa, ab, aS, aT, aU, ac, aV, ad, ae, af int32
	var aW, aX, aY, ag, ah, ai, aj, aZ, a0, a1, ak, al, am, an, a2, a3 int32
	var a4, ao, ap, aq, ar, a5, a6, a7, as, a8, a9, ba, bb, at, bc, bd int32
	var au, be, av, aw int32
	ax = m.G0
	o = 16
	b = ax - o
	m.G0 = b
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1029)))
	if ay&o != 0 {
		goto c
	}
	p = 488
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0+p)))
	if q != 0 {
		goto e
	}
f:
	aw = 0
g:
	m.G0 = b + 16
	return aw
c:
	p = 712
	goto d
e:
	h = q
h:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	r = b + 4
	d = b + 8
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	e = Fn27950(m, i, 9158081)
	a = m.M
	if e != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	s = 2
j:
	if s != 0 {
		goto a
	}
	t = b + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aA == 58 {
		goto k
	}
	v = 5
l:
	if v == 0 {
		goto m
	}
	z = b + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aE == 59 {
		goto n
	}
	B = 5
o:
	if B != 0 {
		goto a
	}
	C = b + 4
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	l = aF
p:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(D != 32)&base.B2i32(D != 9) == 0 {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if aH != 0 {
		goto a
	}
	F = 9355702
	G = 0
r:
	c = b + 8
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if H == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	f = H - 1
	n = aI
s:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(I != 32)&base.B2i32(I != 9) == 0 {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	g = f
u:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g+aJ))))
	if base.B2i32(N != 32)&base.B2i32(N != 9) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	O = g - 1
	if O != -1 {
		g = O
		goto u
	}
b:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+2060))
	if aK != 0 {
		goto v
	}
w:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2075)))
	if T == 2 {
		goto x
	}
	Y = T
y:
	if Y == 3 {
		goto z
	}
A:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if aV&2 != 0 {
		goto B
	}
C:
	if base.B2i32(uint32(l1) < 20) == 0 {
		goto D
	}
E:
	al = b + 8
	am = 8655688
	an = Fn27955(m, am)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if an == a2 {
		goto F
	}
	ao = 0
G:
	if ao == 0 {
		goto H
	}
I:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1031)))
	if a8&64 != 0 {
		goto J
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+1536))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	bb = Fn21689(m, a9, ba)
	a = m.M
	at = bb
K:
	if at == 0 {
		goto a
	}
L:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	au = Fn21513(m, l2, bc, bd, F, G)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto M
	}
	if au != 0 {
		aw = au
		goto g
	}
a:
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if av != 0 {
		h = av
		goto h
	}
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(r))) = e + i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	s = 0
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(t))) = u + 1
	v = 0
	goto l
m:
	w = b + 4
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	j = aB
N:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(x != 32)&base.B2i32(x != 9) == 0 {
		goto O
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aC == 0 {
		goto a
	}
	aD = Fn27955(m, k)
	a = m.M
	F = k
	G = aD
	goto r
O:
	y = j + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = y
	j = y
	goto N
n:
	*(*int32)(unsafe.Add(a, uint32(z))) = A + 1
	B = 0
	goto o
q:
	E = l + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = E
	l = E
	goto p
t:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	J = 1
	K = n + J
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	L = f - J
	if L != -1 {
		f = L
		n = K
		goto s
	}
	goto b
v:
	P = b + 8
	Q = 8439367
	R = Fn27955(m, Q)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if R == aL {
		goto P
	}
	S = 0
Q:
	if S != 0 {
		goto a
	}
	goto w
P:
	aM = *(*int32)(unsafe.Add(a, uint32(P)))
	aN = Fn21887(m, aM, Q, R)
	a = m.M
	S = base.B2i32(aN != 0)
	goto Q
x:
	U = b + 8
	V = 8815322
	W = Fn27955(m, V)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if W == aO {
		goto R
	}
	X = 0
S:
	if X != 0 {
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2075)))
	Y = aR
	goto y
R:
	aP = *(*int32)(unsafe.Add(a, uint32(U)))
	aQ = Fn21887(m, aP, V, W)
	a = m.M
	X = base.B2i32(aQ != 0)
	goto S
z:
	Z = b + 8
	aa = 8815322
	ab = Fn27955(m, aa)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if ab == aS {
		goto T
	}
	ac = 0
U:
	if ac != 0 {
		goto a
	}
	goto A
T:
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	aU = Fn21887(m, aT, aa, ab)
	a = m.M
	ac = base.B2i32(aU != 0)
	goto U
B:
	ad = b + 8
	ae = 8737307
	af = Fn27955(m, ae)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if af == aW {
		goto V
	}
	ag = 0
W:
	if ag != 0 {
		goto a
	}
	goto C
V:
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	aY = Fn21887(m, aX, ae, af)
	a = m.M
	ag = base.B2i32(aY != 0)
	goto W
D:
	ah = b + 8
	ai = 8763167
	aj = Fn27955(m, ai)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if aj == aZ {
		goto X
	}
	ak = 0
Y:
	if ak != 0 {
		goto a
	}
	goto E
X:
	a0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a1 = Fn21887(m, a0, ai, aj)
	a = m.M
	ak = base.B2i32(a1 != 0)
	goto Y
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(al)))
	a4 = Fn21887(m, a3, am, an)
	a = m.M
	ao = base.B2i32(a4 != 0)
	goto G
H:
	ap = b + 8
	aq = 8842163
	ar = Fn27955(m, aq)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if ar == a5 {
		goto Z
	}
	as = 0
aa:
	if as == 0 {
		goto L
	}
	goto I
Z:
	a6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	a7 = Fn21887(m, a6, aq, ar)
	a = m.M
	as = base.B2i32(a7 != 0)
	goto aa
J:
	at = 1
	goto K
M:
	return 0
}
func Fn21824(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, s, t, D, E, e, F, G, o, H, u, I, J, b, K int32
	var L, p, N, v, f, w, O, g, h, P, x, y, q, r, Q, d int32
	var z, A, R, i, j, S, k, l, B, C, T, U int32
	n = 0
	c = l0 + 200
	s = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if s == n {
		goto g
	}
	e = s
h:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if G&1 == 0 {
		d = e
		goto c
	}
	if e != 0 {
		goto i
	}
j:
	I = *(*int32)(unsafe.Add(a, _consts[95]))
	J = *(*int32)(unsafe.Add(a, _consts[96]))
	b = m.T0[J].(func(*base.Module, int32, int32) int32)(m, 1, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if b == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b))) = 23805680
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	L = *(*int32)(unsafe.Add(a, _consts[97]))
	p = m.T0[L].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if p != 0 {
		C = p
		goto d
	}
	if p != 0 {
		goto l
	}
	v = b
m:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(w) <= uint32(O) {
		goto o
	}
	g = f
p:
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h != 0 {
		goto q
	}
	q = g + 4
	r = n
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(q))) = v
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	d = Q
c:
	z = 0
	if d == z {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(A) <= uint32(R) {
		k = d
		l = c
		goto b
	}
	i = d
s:
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j != 0 {
		goto t
	}
	k = 0
	l = i + 4
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l))) = l1
	B = z
u:
	return B
d:
	T = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[T].(func(*base.Module, int32))(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return C
g:
	t = Fn21820(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if t != 0 {
		B = t
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	e = E
	goto h
a:
	return 0
i:
	o = e
v:
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	if H == 23805680 {
		d = e
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if u != 0 {
		o = u
		goto v
	}
	goto j
k:
	C = 27
	goto d
l:
	v = 0
	goto m
n:
	q = c
	r = n
	goto e
o:
	x = f
	y = c
w:
	q = y
	r = x
	goto e
x:
	x = h
	y = g + 4
	goto w
q:
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(P) < uint32(w) {
		g = h
		goto p
	}
	goto x
r:
	k = 0
	l = c
	goto b
f:
	k = j
	l = i + 4
	goto b
t:
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(S) < uint32(A) {
		i = j
		goto s
	}
	goto f
	goto f
}
func Fn22360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, k, S, d, r, s, e, t, u, l, n, o, p, c, v, w int32
	var x, y, z, A, f, b, B, C, g, D, E, h, F, G, H, I int32
	var i, J, K, L, N, O, P, T, Q, q, U, R, V, W, X int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = j - k
	S = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	d = l5 - 1
	if d == 0 {
	} else {
		r = d & 3
		if r != 0 {
			s = l4
			e = 0
			t = j
			u = k
			for {
				l = s + 4
				n = 1
				o = int32(*(*uint8)(unsafe.Add(a, uint32(l3+e+n))))
				p = int32(*(*uint8)(unsafe.Add(a, uint32(l2+e+n))))
				*(*int32)(unsafe.Add(a, uint32(l))) = u - (t + o) + p
				c = e + n
				if r != c {
					s = l
					e = c
					t = p
					u = o
					continue
				}
				break
				break
			}
			v = l2 + c
			w = l3 + c
			x = l
			y = p
			z = o
			A = d - c
		} else {
			v = l2
			w = l3
			x = l4
			y = j
			z = k
			A = d
		}
		if uint32(l5-2) < 3 {
		} else {
			f = 0
			b = x + 16
			B = y
			C = z
			for {
				g = w + f
				D = 1
				E = int32(*(*uint8)(unsafe.Add(a, uint32(g+D))))
				h = v + f
				F = int32(*(*uint8)(unsafe.Add(a, uint32(h+D))))
				*(*int32)(unsafe.Add(a, uint32(b-12))) = C - (B + E) + F
				G = 2
				H = int32(*(*uint8)(unsafe.Add(a, uint32(g+G))))
				I = int32(*(*uint8)(unsafe.Add(a, uint32(h+G))))
				*(*int32)(unsafe.Add(a, uint32(b-8))) = E - (F + H) + I
				i = 4
				J = 3
				K = int32(*(*uint8)(unsafe.Add(a, uint32(g+J))))
				L = int32(*(*uint8)(unsafe.Add(a, uint32(h+J))))
				*(*int32)(unsafe.Add(a, uint32(b-i))) = H - (I + K) + L
				N = int32(*(*uint8)(unsafe.Add(a, uint32(h+i))))
				O = int32(*(*uint8)(unsafe.Add(a, uint32(g+i))))
				*(*int32)(unsafe.Add(a, uint32(b))) = N + (K - (L + O))
				P = f + i
				if A != P {
					f = P
					b = b + 16
					B = N
					C = O
					continue
				}
				break
				break
			}
		}
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if T == 0 {
	} else {
		Q = S + l1<<2
		q = Q + 52
		U = *(*int32)(unsafe.Add(a, uint32(q)))
		R = U - 1
		*(*int32)(unsafe.Add(a, uint32(q))) = R
		if R != 0 {
		} else {
			V = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			W = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			X = base.I32_div_u_s(V, W)
			*(*int32)(unsafe.Add(a, uint32(q))) = X
			*(*int32)(unsafe.Add(a, uint32(Q+12))) = 15010
		}
	}
	return
}
func Fn22374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, O, P, c, r, s, d, t, u, n, Q, o, p, v, w, e int32
	var x, y, z, A, B, f, b, C, D, g, E, F, h, R, i, j int32
	var k, G, S, H, I, T, J, U, K, V, L, q, W, N, X, Y int32
	var Z int32
	l = int32(*(*int16)(unsafe.Add(a, uint32(l2))))
	O = int32(*(*int16)(unsafe.Add(a, uint32(l3))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l - O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	c = l5 - 1
	if c == 0 {
	} else {
		r = c & 3
		if r != 0 {
			s = l4
			d = 0
			t = l
			u = c
			for {
				n = 2
				Q = int32(*(*int16)(unsafe.Add(a, uint32(l3+d+n))))
				o = s + 4
				p = int32(*(*int16)(unsafe.Add(a, uint32(l2+d+n))))
				v = 1
				*(*int32)(unsafe.Add(a, uint32(o))) = p - (t+Q)>>(uint(v)%32)
				w = u - v
				e = d + n
				if r<<1 != e {
					s = o
					d = e
					t = p
					u = w
					continue
				}
				break
				break
			}
			x = l2 + e
			y = l3 + e
			z = o
			A = p
			B = w
		} else {
			x = l2
			y = l3
			z = l4
			A = l
			B = c
		}
		if uint32(l5-2) < 3 {
		} else {
			f = 0
			b = z + 16
			C = A
			D = B
			for {
				g = x + f
				E = 2
				F = int32(*(*int16)(unsafe.Add(a, uint32(g+E))))
				h = y + f
				R = int32(*(*int16)(unsafe.Add(a, uint32(h+E))))
				i = 1
				*(*int32)(unsafe.Add(a, uint32(b-12))) = F - (C+R)>>(uint(i)%32)
				j = 8
				k = 4
				G = int32(*(*int16)(unsafe.Add(a, uint32(g+k))))
				S = int32(*(*int16)(unsafe.Add(a, uint32(h+k))))
				*(*int32)(unsafe.Add(a, uint32(b-j))) = G - (F+S)>>(uint(i)%32)
				H = 6
				I = int32(*(*int16)(unsafe.Add(a, uint32(g+H))))
				T = int32(*(*int16)(unsafe.Add(a, uint32(h+H))))
				*(*int32)(unsafe.Add(a, uint32(b-k))) = I - (G+T)>>(uint(i)%32)
				J = int32(*(*int16)(unsafe.Add(a, uint32(g+j))))
				U = int32(*(*int16)(unsafe.Add(a, uint32(h+j))))
				*(*int32)(unsafe.Add(a, uint32(b))) = J - (I+U)>>(uint(i)%32)
				K = D - k
				if K != 0 {
					f = f + j
					b = b + 16
					C = J
					D = K
					continue
				}
				break
				break
			}
		}
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if V == 0 {
	} else {
		L = P + l1<<2
		q = L + 52
		W = *(*int32)(unsafe.Add(a, uint32(q)))
		N = W - 1
		*(*int32)(unsafe.Add(a, uint32(q))) = N
		if N != 0 {
		} else {
			X = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			Y = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			Z = base.I32_div_u_s(X, Y)
			*(*int32)(unsafe.Add(a, uint32(q))) = Z
			*(*int32)(unsafe.Add(a, uint32(L+12))) = 15021
		}
	}
	return
}
func Fn22384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, O, P, c, r, s, d, t, u, n, Q, o, p, v, w, e int32
	var x, y, z, A, B, f, b, C, D, g, E, F, h, R, i, j int32
	var k, G, S, H, I, T, J, U, K, V, L, q, W, N, X, Y int32
	var Z int32
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l - O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	c = l5 - 1
	if c == 0 {
	} else {
		r = c & 3
		if r != 0 {
			s = l4
			d = 0
			t = l
			u = c
			for {
				n = 2
				Q = int32(*(*uint16)(unsafe.Add(a, uint32(l3+d+n))))
				o = s + 4
				p = int32(*(*uint16)(unsafe.Add(a, uint32(l2+d+n))))
				v = 1
				*(*int32)(unsafe.Add(a, uint32(o))) = p - int32(uint32(t+Q)>>(uint(v)%32))
				w = u - v
				e = d + n
				if r<<1 != e {
					s = o
					d = e
					t = p
					u = w
					continue
				}
				break
				break
			}
			x = l2 + e
			y = l3 + e
			z = o
			A = p
			B = w
		} else {
			x = l2
			y = l3
			z = l4
			A = l
			B = c
		}
		if uint32(l5-2) < 3 {
		} else {
			f = 0
			b = z + 16
			C = A
			D = B
			for {
				g = x + f
				E = 2
				F = int32(*(*uint16)(unsafe.Add(a, uint32(g+E))))
				h = y + f
				R = int32(*(*uint16)(unsafe.Add(a, uint32(h+E))))
				i = 1
				*(*int32)(unsafe.Add(a, uint32(b-12))) = F - int32(uint32(C+R)>>(uint(i)%32))
				j = 8
				k = 4
				G = int32(*(*uint16)(unsafe.Add(a, uint32(g+k))))
				S = int32(*(*uint16)(unsafe.Add(a, uint32(h+k))))
				*(*int32)(unsafe.Add(a, uint32(b-j))) = G - int32(uint32(F+S)>>(uint(i)%32))
				H = 6
				I = int32(*(*uint16)(unsafe.Add(a, uint32(g+H))))
				T = int32(*(*uint16)(unsafe.Add(a, uint32(h+H))))
				*(*int32)(unsafe.Add(a, uint32(b-k))) = I - int32(uint32(G+T)>>(uint(i)%32))
				J = int32(*(*uint16)(unsafe.Add(a, uint32(g+j))))
				U = int32(*(*uint16)(unsafe.Add(a, uint32(h+j))))
				*(*int32)(unsafe.Add(a, uint32(b))) = J - int32(uint32(I+U)>>(uint(i)%32))
				K = D - k
				if K != 0 {
					f = f + j
					b = b + 16
					C = J
					D = K
					continue
				}
				break
				break
			}
		}
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if V == 0 {
	} else {
		L = P + l1<<2
		q = L + 52
		W = *(*int32)(unsafe.Add(a, uint32(q)))
		N = W - 1
		*(*int32)(unsafe.Add(a, uint32(q))) = N
		if N != 0 {
		} else {
			X = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			Y = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			Z = base.I32_div_u_s(X, Y)
			*(*int32)(unsafe.Add(a, uint32(q))) = Z
			*(*int32)(unsafe.Add(a, uint32(L+12))) = 15032
		}
	}
	return
}
func Fn22507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, P, Q, R, S, j, k, l, c, n, o, d, p, T, q, A int32
	var U, r, s, e, B, f, t, g, C, h, V, u, i, D, v, E int32
	var W, w, F, G, H, I, J, K, L, x, N, X, y, O, Y, z int32
	if 0 < l4 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+324))
		P = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		Q = *(*int32)(unsafe.Add(a, uint32(P&3<<2)+uint32(_consts[98])))
		R = *(*int32)(unsafe.Add(a, uint32(l1)))
		S = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		j = l2
		k = l3
		l = l4
		c = Q
		n = S
		for {
			o = *(*int32)(unsafe.Add(a, uint32(R+j<<2)))
			d = *(*int32)(unsafe.Add(a, uint32(k)))
			if d&3 != 0 {
				p = 1
				T = int32(*(*int16)(unsafe.Add(a, uint32(o))))
				q = int32(*(*int16)(unsafe.Add(a, uint32(b+c&255<<(uint(p)%32)+T<<(uint(p)%32)))))
				A = 3
				U = q<<(uint(A)%32)&2016 | int32(uint32(q)>>(uint(A)%32)) | q<<8&63488
				*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(U)
				r = o + 2
				s = d + 4
				e = n - p
			} else {
				r = o
				s = d
				e = n
			}
			B = int32(uint32(e) >> 1)
			if B != 0 {
				f = r
				t = s
				g = c
				C = B
				for {
					h = 1
					V = int32(*(*int16)(unsafe.Add(a, uint32(f))))
					u = int32(*(*int16)(unsafe.Add(a, uint32(b+g&255<<(uint(h)%32)+V<<(uint(h)%32)))))
					i = 3
					D = 2016
					v = 8
					E = 63488
					W = int32(*(*int16)(unsafe.Add(a, uint32(f+2))))
					w = int32(*(*int16)(unsafe.Add(a, uint32(b+int32(uint32(g)>>7)&510+W<<(uint(h)%32)))))
					F = 16
					*(*int32)(unsafe.Add(a, uint32(t))) = u<<(uint(i)%32)&D | int32(uint32(u)>>(uint(i)%32)) | u<<(uint(v)%32)&E | (w<<(uint(i)%32)&D|int32(uint32(w)>>(uint(i)%32))|w<<(uint(v)%32)&E)<<(uint(F)%32)
					G = f + 4
					H = t + v
					I = base.I32_rotl(g, F)
					J = C - h
					if J != 0 {
						f = G
						t = H
						g = I
						C = J
						continue
					}
					break
					break
				}
				K = G
				L = H
				x = I
			} else {
				K = r
				L = s
				x = c
			}
			if e&1 != 0 {
				N = 1
				X = int32(*(*int16)(unsafe.Add(a, uint32(K))))
				y = int32(*(*int16)(unsafe.Add(a, uint32(b+x&255<<(uint(N)%32)+X<<(uint(N)%32)))))
				O = 3
				Y = y<<(uint(O)%32)&2016 | int32(uint32(y)>>(uint(O)%32)) | y<<8&63488
				*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(Y)
			} else {
			}
			z = 1
			if uint32(z) < uint32(l) {
				j = j + z
				k = k + 4
				l = l - z
				c = x
				n = e
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, P, Q, R, S, j, k, l, c, n, o, d, p, T, q, A int32
	var U, r, s, e, B, f, t, g, C, V, h, u, i, D, v, E int32
	var F, W, w, G, H, I, J, K, L, x, N, X, y, O, Y, z int32
	if 0 < l4 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+324))
		P = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		Q = *(*int32)(unsafe.Add(a, uint32(P&3<<2)+uint32(_consts[99])))
		R = *(*int32)(unsafe.Add(a, uint32(l1)))
		S = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		j = l2
		k = l3
		l = l4
		c = Q
		n = S
		for {
			o = *(*int32)(unsafe.Add(a, uint32(R+j<<2)))
			d = *(*int32)(unsafe.Add(a, uint32(k)))
			if d&3 != 0 {
				p = 1
				T = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
				q = int32(*(*uint16)(unsafe.Add(a, uint32(b+c&255<<(uint(p)%32)+T<<(uint(p)%32)))))
				A = 3
				U = q<<(uint(A)%32)&2016 | int32(uint32(q)>>(uint(A)%32)) | q<<8&63488
				*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(U)
				r = o + 2
				s = d + 4
				e = n - p
			} else {
				r = o
				s = d
				e = n
			}
			B = int32(uint32(e) >> 1)
			if B != 0 {
				f = r
				t = s
				g = c
				C = B
				for {
					V = int32(*(*uint16)(unsafe.Add(a, uint32(f+2))))
					h = 1
					u = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(g)>>7)&510+V<<(uint(h)%32)))))
					i = 3
					D = 2016
					v = 8
					E = 63488
					F = 16
					W = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
					w = int32(*(*uint16)(unsafe.Add(a, uint32(b+g&255<<(uint(h)%32)+W<<(uint(h)%32)))))
					*(*int32)(unsafe.Add(a, uint32(t))) = (u<<(uint(i)%32)&D|int32(uint32(u)>>(uint(i)%32))|u<<(uint(v)%32)&E)<<(uint(F)%32) | (w<<(uint(i)%32)&D | int32(uint32(w)>>(uint(i)%32)) | w<<(uint(v)%32)&E)
					G = f + 4
					H = t + v
					I = base.I32_rotl(g, F)
					J = C - h
					if J != 0 {
						f = G
						t = H
						g = I
						C = J
						continue
					}
					break
					break
				}
				K = G
				L = H
				x = I
			} else {
				K = r
				L = s
				x = c
			}
			if e&1 != 0 {
				N = 1
				X = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
				y = int32(*(*uint16)(unsafe.Add(a, uint32(b+x&255<<(uint(N)%32)+X<<(uint(N)%32)))))
				O = 3
				Y = y<<(uint(O)%32)&2016 | int32(uint32(y)>>(uint(O)%32)) | y<<8&63488
				*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(Y)
			} else {
			}
			z = 1
			if uint32(z) < uint32(l) {
				j = j + z
				k = k + 4
				l = l - z
				c = x
				n = e
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22535(m *base.Module, l0 int32) {
	a := m.M
	var e, s, t, f, i, u, v, j, w, k, x, y, z, A, B, C int32
	var D, E, F, d, l, b, n, c, g, o, h, p, q, G, r, H int32
	e = 0
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < e {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if uint32(i-8) < 4294967289 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if v != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	if j < 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if j < w {
		goto d
	}
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 16
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	m.T0[E].(func(*base.Module, int32))(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if d <= 0 {
		goto b
	}
	l = d & 7
	if 8 <= uint32(d) {
		goto f
	}
	o = e
g:
	h = o<<2 + f + 96
	p = l
h:
	*(*int32)(unsafe.Add(a, uint32(h))) = 15205
	q = p - 1
	if q != 0 {
		h = h + 4
		p = q
		goto h
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	if G != 0 {
		goto i
	}
	r = 15207
j:
	*(*int32)(unsafe.Add(a, uint32(f)+136)) = r
	H = m.G0
	m.G0 = H + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return
f:
	b = f
	n = e
k:
	c = 15205
	*(*int32)(unsafe.Add(a, uint32(b+124))) = c
	*(*int32)(unsafe.Add(a, uint32(b+120))) = c
	*(*int32)(unsafe.Add(a, uint32(b+116))) = c
	*(*int32)(unsafe.Add(a, uint32(b+112))) = c
	*(*int32)(unsafe.Add(a, uint32(b+108))) = c
	*(*int32)(unsafe.Add(a, uint32(b+104))) = c
	*(*int32)(unsafe.Add(a, uint32(b+100))) = c
	*(*int32)(unsafe.Add(a, uint32(b+96))) = c
	g = n + 8
	if d&2147483640 != g {
		b = b + 32
		n = g
		goto k
	}
	if l == 0 {
		goto b
	}
	o = g
	goto g
i:
	r = 15206
	goto j
}
func Fn22546(m *base.Module, l0 int32) {
	a := m.M
	var e, s, t, f, i, u, v, j, w, k, x, y, z, A, B, C int32
	var D, E, F, d, l, b, n, c, g, o, h, p, q, G, r, H int32
	e = 0
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < e {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if uint32(i-8) < 4294967289 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if v != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	if j < 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if j < w {
		goto d
	}
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 16
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	m.T0[E].(func(*base.Module, int32))(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if d <= 0 {
		goto b
	}
	l = d & 7
	if 8 <= uint32(d) {
		goto f
	}
	o = e
g:
	h = o<<2 + f + 96
	p = l
h:
	*(*int32)(unsafe.Add(a, uint32(h))) = 15216
	q = p - 1
	if q != 0 {
		h = h + 4
		p = q
		goto h
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	if G != 0 {
		goto i
	}
	r = 15218
j:
	*(*int32)(unsafe.Add(a, uint32(f)+136)) = r
	H = m.G0
	m.G0 = H + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return
f:
	b = f
	n = e
k:
	c = 15216
	*(*int32)(unsafe.Add(a, uint32(b+124))) = c
	*(*int32)(unsafe.Add(a, uint32(b+120))) = c
	*(*int32)(unsafe.Add(a, uint32(b+116))) = c
	*(*int32)(unsafe.Add(a, uint32(b+112))) = c
	*(*int32)(unsafe.Add(a, uint32(b+108))) = c
	*(*int32)(unsafe.Add(a, uint32(b+104))) = c
	*(*int32)(unsafe.Add(a, uint32(b+100))) = c
	*(*int32)(unsafe.Add(a, uint32(b+96))) = c
	g = n + 8
	if d&2147483640 != g {
		b = b + 32
		n = g
		goto k
	}
	if l == 0 {
		goto b
	}
	o = g
	goto g
i:
	r = 15217
	goto j
}
func Fn22550(m *base.Module, l0 int32) {
	a := m.M
	var e, s, t, f, i, u, v, j, w, k, x, y, z, A, B, C int32
	var D, E, F, d, l, b, n, c, g, o, h, p, q, G, r, H int32
	e = 0
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < e {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if uint32(i-8) < 4294967289 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if v != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	if j < 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if j < w {
		goto d
	}
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 16
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	m.T0[E].(func(*base.Module, int32))(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if d <= 0 {
		goto b
	}
	l = d & 7
	if 8 <= uint32(d) {
		goto f
	}
	o = e
g:
	h = o<<2 + f + 96
	p = l
h:
	*(*int32)(unsafe.Add(a, uint32(h))) = 15227
	q = p - 1
	if q != 0 {
		h = h + 4
		p = q
		goto h
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	if G != 0 {
		goto i
	}
	r = 15229
j:
	*(*int32)(unsafe.Add(a, uint32(f)+136)) = r
	H = m.G0
	m.G0 = H + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return
f:
	b = f
	n = e
k:
	c = 15227
	*(*int32)(unsafe.Add(a, uint32(b+124))) = c
	*(*int32)(unsafe.Add(a, uint32(b+120))) = c
	*(*int32)(unsafe.Add(a, uint32(b+116))) = c
	*(*int32)(unsafe.Add(a, uint32(b+112))) = c
	*(*int32)(unsafe.Add(a, uint32(b+108))) = c
	*(*int32)(unsafe.Add(a, uint32(b+104))) = c
	*(*int32)(unsafe.Add(a, uint32(b+100))) = c
	*(*int32)(unsafe.Add(a, uint32(b+96))) = c
	g = n + 8
	if d&2147483640 != g {
		b = b + 32
		n = g
		goto k
	}
	if l == 0 {
		goto b
	}
	o = g
	goto g
i:
	r = 15228
	goto j
}
func Fn23075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, x, e, f, y, i, j, k, l, n, o, p, c, z, q int32
	var A, r, B, C, D, E, F, d, G, H, s, g, t, I, J, K int32
	var h, L, N, O, P, u, Q, v, R, S, T, U, V, W, X, Y int32
	_, _, _ = T, V, X
	w = m.G0
	b = w - 224
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if x == 0 {
		goto c
	}
	e = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if f < 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = e >> 5
	if e < 0 {
		goto f
	}
	k = j
g:
	if f < k {
		goto h
	}
	l = j
	n = i
i:
	if e < 0 {
		goto j
	}
	o = l
k:
	if f != o {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = f
c:
	m.G0 = b + 224
	return
h:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 23949056
	p = b + 220
	c = Fn23990(m, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	r = *(*int32)(unsafe.Add(a, uint32(A)+992))
	if r != 0 {
		h = r
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+156))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = Fn23983(m, B+8, E, 0, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if 0 < H {
		goto b
	}
	if d == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	g = *(*int32)(unsafe.Add(a, uint32(s)+992))
	if g != 0 {
		goto m
	}
	t = d
n:
	*(*int32)(unsafe.Add(a, uint32(s)+992)) = t
	if g == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	m.T0[J].(func(*base.Module, int32))(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = g
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if 0 < L {
		goto b
	}
	Fn23987(m, h, l1, q, c, p)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if 0 < O {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+68))
	u = 0
	Q = *(*int32)(unsafe.Add(a, uint32(c)+64))
	v = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if base.B2i32(P&256 == u)&base.B2i32(u < Q) != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = v + q
b:
	T = Fn26647(m, c+136)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn26647(m, c+72)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn23530(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
e:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = e >> 5
	n = y
	goto i
f:
	k = i
	goto g
j:
	o = n
	goto k
a:
	return
l:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 7
	goto b
m:
	t = g
	goto n
o:
	h = d
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = v
	R = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn23994(m, c, l2, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23327(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, T, b, U, V, f, W, g, t, u, v, w, X, Y, h, i int32
	var x, y, z int32
	var Z, j, c, aa, ab, A, B, k, l, C, D, n, d, ac, ad, E float64
	var F, o, G, H, p, e, ae, af, I, J, q, K, L float64
	var N, O, P, r, Q, ag, R, ah, S int64
	s = 0
	T = m.G0
	b = T + -64
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if U <= s {
		goto c
	}
	z = s
d:
	m.G0 = b - -64
	return z
c:
	Fn24923(m, 8, 15941)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = Fn22893(m, 25703192, l0, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != 0 {
		h = f
		i = g
		goto b
	}
	if 0 < g {
		h = f
		i = g
		goto b
	}
	Z = *(*float64)(unsafe.Add(a, _consts[100]))
	j = base.F64_add(base.F64_mul(base.F64_floor(base.F64_mul(Z, base.F64_convert_i32_s(l0))), float64(8.64e+07)), float64(-4.25215872e+13))
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	*(*float64)(unsafe.Add(a, uint32(b))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(t)
	c = math.Float64frombits(uint64(0x7ff8000000000000))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn22891(m, b)
	a = m.M
	aa = *(*float64)(unsafe.Add(a, uint32(b)+32))
	ab = *(*float64)(unsafe.Add(a, uint32(b)+16))
	A = base.F64_sub(aa, ab)
	B = float64(180)
	k = *(*float64)(unsafe.Add(a, _consts[101]))
	l = base.F64_div(base.F64_mul(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(A, float64(6.283185307179586))), float64(-6.283185307179586)), A), B), k)
	if base.F64_gt(l, B) != 0 {
		goto e
	}
	C = l
f:
	if base.F64_ge(C, float64(0)) != 0 {
		goto g
	}
	H = j
h:
	p = base.F64_add(H, float64(8.64e+07))
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	*(*float64)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(v)
	e = math.Float64frombits(uint64(0x7ff8000000000000))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = e
	Fn22891(m, b)
	a = m.M
	ae = *(*float64)(unsafe.Add(a, uint32(b)+32))
	af = *(*float64)(unsafe.Add(a, uint32(b)+16))
	I = base.F64_sub(ae, af)
	J = float64(180)
	q = base.F64_div(base.F64_mul(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(I, float64(6.283185307179586))), float64(-6.283185307179586)), I), J), k)
	if base.F64_gt(q, J) != 0 {
		goto i
	}
	K = q
j:
	if base.F64_lt(K, float64(0)) != 0 {
		H = p
		goto h
	}
	L = p
k:
	r = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_trunc(L), float64(4.25215872e+13)))
	Q = 86400000
	if 0 <= r {
		goto l
	}
	R = 1
	ah = base.I64_div_s(r+R, Q)
	S = ah - R
m:
	w = base.I32_wrap_i64(S) + 1
	Fn22894(m, 25703192, l0, w, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = w
	i = Y
b:
	x = 0
	if i <= x {
		goto n
	}
	y = x
o:
	z = y
	goto d
a:
	return 0
e:
	C = base.F64_add(l, float64(-360))
	goto f
g:
	D = j
p:
	n = base.F64_add(D, float64(-8.64e+07))
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	*(*float64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(u)
	d = math.Float64frombits(uint64(0x7ff8000000000000))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = d
	Fn22891(m, b)
	a = m.M
	ac = *(*float64)(unsafe.Add(a, uint32(b)+32))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+16))
	E = base.F64_sub(ac, ad)
	F = float64(180)
	o = base.F64_div(base.F64_mul(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(E, float64(6.283185307179586))), float64(-6.283185307179586)), E), F), k)
	if base.F64_gt(o, F) != 0 {
		goto q
	}
	G = o
r:
	if base.F64_ge(G, float64(0)) != 0 {
		D = n
		goto p
	}
	L = n
	goto k
q:
	G = base.F64_add(o, float64(-360))
	goto r
i:
	K = base.F64_add(q, float64(-360))
	goto j
l:
	ag = base.I64_div_s(r, Q)
	S = ag
	goto m
n:
	y = h
	goto o
}
func Fn23469(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, L, f, N, w, O, P, g, Q, R, j, h, x, y, z, k int32
	var l, A, n, B, o, S, p, q, T, d, U, C, r, i, D, E int32
	var s, F, G, H, t, I, u, v, V, W, J, X, Y, Z, aa, ab int32
	var ac, b, ad, ae, af, K, ag, ah, ai, aj, ak, al, am, e int32
	_, _ = V, Z
	c = 0
	L = m.G0
	f = L + -64
	m.G0 = f
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c < N {
		e = c
		goto b
	}
	w = Fn25405(m, 24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if w == 0 {
		goto g
	}
	g = Fn26996(m, w, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < R {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 15796
	j = l0 + 120
	h = c
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if h != 0 {
		goto i
	}
	k = 0
j:
	l = x + k<<4 + 24
	A = k
k:
	n = l + 16
	B = 1
	o = A + B
	S = *(*int32)(unsafe.Add(a, uint32(l-8)))
	switch S - B {
	case 0:
		goto d
	default:
		l = n
		A = o
		goto k
	case 4:
		goto l
	}
b:
	m.G0 = f - -64
	return e
a:
	return 0
g:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < P {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	e = c
	goto b
c:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	m.T0[al].(func(*base.Module, int32))(m, g)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	e = c
	goto b
m:
	b = Fn25405(m, 116)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if b == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 32
	af = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b))) = 24328000
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	*(*int32)(unsafe.Add(a, uint32(b))) = 23905948
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ag <= K {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	m.T0[ai].(func(*base.Module, int32))(m, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = c
	goto b
i:
	y = *(*int32)(unsafe.Add(a, uint32(x+h<<4)+12))
	if h < y {
		goto p
	}
	z = h
q:
	k = z
	goto j
p:
	z = y
	goto q
d:
	goto m
l:
	if o-1 < -1 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(n-4)))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	T = m.G0
	d = T - 16
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	r = base.I32_extend16_s(C)
	if r < 0 {
		goto r
	}
	i = r >> 5
s:
	if p < i {
		goto t
	}
	D = i
u:
	E = 0
	if E <= p {
		goto v
	}
	s = E
w:
	if C&17 == 0 {
		goto x
	}
y:
	u = -2
	v = l0 + 126
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v + s<<1
	V = Fn26636(m, f, 0, d+12, u)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	m.G0 = d + 16
	J = Fn26646(m, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if J != 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < Y {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
f:
	Z = Fn26647(m, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn27005(m, g, J, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ac <= 0 {
		h = o
		goto h
	}
	goto c
r:
	i = U
	goto s
t:
	D = p
	goto u
v:
	s = D
	goto w
x:
	F = i - s
	if q < F {
		goto z
	}
	G = F
A:
	H = 0
	if H <= q {
		goto B
	}
	t = H
C:
	if r&2 != 0 {
		goto D
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if I != 0 {
		u = t
		v = I
		goto e
	}
	goto y
z:
	G = q
	goto A
B:
	t = G
	goto C
D:
	u = t
	v = l0 + 126
	goto e
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ae {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto c
o:
	e = b
	goto b
}
func Fn23519(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, h, k, e, l, C, n, D, o, f, d, E, g, p, F int32
	var i, G, c, R, H, I, q, j, J, b, r, s, t, K, S, u int32
	var v, T, w, U, x, y, z, L, A, N, O, B int32
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	k = l0
	l = l1
	n = P
	o = Q
	h = k
	e = l
	C = n
	D = o
e:
	f = base.I32_extend16_s(C)
	d = int32(*(*int16)(unsafe.Add(a, uint32(e)+2)))
	E = int32(*(*int16)(unsafe.Add(a, uint32(e))))
	g = base.I32_extend16_s(D) + f
	p = d + E
	if g < p {
		k = e
		l = h
		n = d
		o = E
		h = k
		e = l
		C = n
		D = o
		goto e
	}
	F = 1
	i = int32(*(*int16)(unsafe.Add(a, uint32(l2)+2)))
	G = int32(*(*int16)(unsafe.Add(a, uint32(l2))))
	c = i + G
	if g+F < c {
		goto f
	}
	if c < g {
		B = F
		goto a
	}
	if p <= f {
		goto g
	}
h:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if d < f {
		goto i
	}
	H = R
j:
	I = base.I32_extend16_s(H)
	if i < I {
		goto k
	}
	q = I
l:
	if c <= q {
		goto m
	}
	j = 2
	J = c << (uint(j) % 32)
	b = c
	r = l2 + G<<(uint(j)%32)
	s = h + J - f<<(uint(j)%32)
	t = J + e - d<<(uint(j)%32)
	K = 0
n:
	if b <= f {
		u = 0
		goto b
	}
	if g < b {
		u = 0
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	u = S
b:
	v = 0
	if b <= d {
		w = v
		goto c
	}
	if p < b {
		w = 0
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	w = T
c:
	if b <= i {
		x = v
		goto d
	}
	if c < b {
		x = v
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	x = U
d:
	y = x + K
	z = u + w
	if uint32(y) < uint32(z) {
		goto o
	}
	L = y - z
	if 1 < uint32(L) {
		goto p
	}
	A = 4
	N = b - 1
	if q < N {
		b = N
		r = r - A
		s = s - A
		t = t - A
		K = L << 28
		goto n
	}
	if z != y {
		goto q
	}
	O = 0
r:
	B = O
a:
	return B
f:
	return -1
g:
	if g < c {
		B = -1
		goto a
	}
	goto h
i:
	H = d
	goto j
k:
	q = i
	goto l
m:
	return 0
o:
	return 1
p:
	return -1
q:
	O = -1
	goto r
}
func Fn23766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var z, A, B, C, D, E, F, G, g, H, I, J, h, K, L, i int32
	var b, j, N, O, k, P, Q, R, S, T, c, f, l, n, U, V int32
	var o, p, W, X, q, d, r, Y, Z, aa, ab, s, ac, ad, ae, af int32
	var e, t, u, ag, ah, v, w, ai, aj, x, y int32
	_, _, _, _ = U, W, ag, ai
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	I = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if J != 0 {
		goto c
	}
	h = l3 + 4
d:
	K = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	L = Fn26901(m, H<<1+h, K)
	a = m.M
	i = L + (B + F)
	b = g - i
	if b <= 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch f - 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		d = 0
	}
b:
	r = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l3, r, l4+d, l5)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	s = aa + d
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, l3, r, s+l4, l5)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = ae + s
	switch f {
	case 0:
		goto h
	default:
		y = e
	case 3:
		goto i
	}
j:
	return y
a:
	return 0
c:
	h = I
	goto d
e:
	j = 0
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	k = m.T0[O].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l3, j, l4, l5)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	S = m.T0[R].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, l3, j, k+l4, l5)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return S + k
g:
	p = b
k:
	W = Fn23212(m, l3, l4, c, 0, l5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	q = p - 1
	if q != 0 {
		p = q
		goto k
	}
	d = b << (uint(base.B2i32(65535 < uint32(c))) % 32)
	goto b
f:
	l = b
l:
	n = 0
	U = Fn23212(m, l3, n, c, n, l5)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = l - 1
	if o != 0 {
		l = o
		goto l
	}
	d = b << (uint(base.B2i32(65535 < uint32(c))) % 32)
	goto b
i:
	w = b
m:
	ai = Fn23212(m, l3, e+l4, c, 0, l5)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = w - 1
	if x != 0 {
		w = x
		goto m
	}
	y = int32(int64(e) + int64(b<<(uint(base.B2i32(65535 < uint32(c)))%32)))
	goto j
h:
	t = g - f - i
n:
	u = 0
	ag = Fn23212(m, l3, u, c, u, l5)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	v = t - 1
	if v != 0 {
		t = v
		goto n
	}
	return int32(int64(e) + int64(b<<(uint(base.B2i32(65535 < uint32(c)))%32)))
}
func Fn23835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var H, c, I, J, s, K, L, N, O, P, b, j, t, Q, R, u int32
	var S, T, U, V, W, X, v, Y, Z, aa, ab, ac, d, f, k, w int32
	var ad, x, e, g, h, i, l, y, z, n, o, p, A, ae, af, B int32
	var ag, ah, C, D, E, q, r, ai, F, G int32
	_, _, _ = O, V, ab
	H = m.G0
	c = H + -64
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	s = Fn26640(m, c, J+708)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn23214(m, l1, l3, s, 35, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn26647(m, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	b = l3 + L
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Q < 0 {
		goto d
	}
	if t != 1 {
		d = b
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+16))
	v = Fn26640(m, c, X+452)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn23214(m, l1, b, v, 36, l4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn26647(m, v)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = b + Z
b:
	f = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = int32(*(*int16)(unsafe.Add(a, uint32(w)+10)))
	if base.B2i32(k == f)&base.B2i32(ad <= f) == f {
		goto e
	}
	G = d
f:
	m.G0 = c - -64
	return G - l3
a:
	return 0
d:
	if t == 2 {
		d = b
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)+16))
	u = Fn26640(m, c, R+388)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn23214(m, l1, b, u, 36, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn26647(m, u)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = b + T
	goto b
e:
	x = k >> 31
	e = k ^ x - x
	g = 1
	h = d
	i = f
	l = w
c:
	y = h + i
	z = 10
	n = base.I32_div_u_s(e, z)
	o = e - n*z
	p = *(*int32)(unsafe.Add(a, uint32(l)+16))
	A = *(*int32)(unsafe.Add(a, uint32(p)+1924))
	if A != -1 {
		goto g
	}
	if o != 0 {
		goto h
	}
	B = p + 260
i:
	ag = Fn23214(m, l1, y, B, 37, l4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	C = ag
j:
	D = 1
	E = i - D
	q = h + C
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = int32(*(*int16)(unsafe.Add(a, uint32(r)+10)))
	F = g + D
	if g < ai {
		e = n
		g = F
		h = q
		i = E
		l = r
		goto c
	}
	if 9 < uint32(e) {
		e = n
		g = F
		h = q
		i = E
		l = r
		goto c
	}
	G = q
	goto f
g:
	ae = Fn23212(m, l1, y, o+A, 37, l4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	C = ae
	goto j
h:
	B = p + o<<6 + 1092
	goto i
}
func Fn23881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, G, H, I, J, i, K, c, j, e, p, q, r, f, L int32
	var k, N, s, t, O, u, v, w, P, Q, g, x, y, z, A, R int32
	var B, l, C, D, n, d, E, o, S, F int32
	h = 0
	if l2 == h {
		goto c
	}
	b = l1 + l2
	if b <= 1 {
		goto d
	}
	if l1 <= 49 {
		goto e
	}
	i = l1
f:
	if l2 <= 49 {
		goto g
	}
	c = l2
h:
	j = 1
	e = l0 + i - j
	p = c + e
	q = l2 - c
	r = q + j
	if r == j {
		goto i
	}
	if uint32(b) <= 49 {
		goto j
	}
	s = b
k:
	if i == 0 {
		goto l
	}
	t = 2
	O = *(*int32)(unsafe.Add(a, uint32(r<<(uint(t)%32))+uint32(_consts[102])))
	u = 0
	v = u - q
	w = v << (uint(t) % 32)
	P = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[102])))
	Q = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[104])))
	g = e
	x = u
m:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	z = int32(uint32(int32(uint32(y)>>(uint(v)%32))*Q) >> 17)
	A = g + c
	if uint32(A) <= uint32(l0+s-1) {
		goto n
	}
o:
	B = (y - z*P) * O
	l = g - 1
	if uint32(l0) <= uint32(l) {
		g = l
		x = B
		goto m
	}
	C = l
	D = B
p:
	n = D
	d = C + c
a:
	if uint32(d) < uint32(l0) {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(n)
	E = d - 1
	if uint32(E) < uint32(l0) {
		goto b
	}
	o = E
q:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(S)
	F = o - 1
	if uint32(l0) <= uint32(F) {
		o = F
		goto q
	}
b:
	return b
c:
	return l1
d:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[102]))))
	I = G * H
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(I)
	return b
e:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[103]))))
	i = J
	goto f
g:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[103]))))
	c = K
	goto h
i:
	if uint32(e) < uint32(l0) {
		n = h
		d = p
		goto a
	}
	f = e
r:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(f+c))) = uint8(L)
	k = f - 1
	if uint32(l0) <= uint32(k) {
		f = k
		goto r
	}
	C = k
	D = h
	goto p
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))))
	s = N
	goto k
l:
	n = 0
	d = p
	goto a
n:
	R = z + x
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(R)
	goto o
}
func Fn23947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, g, b, x, l, n, o, y, p, q, r, z, A, B, C, s int32
	var D, E, F, G, H, d, f, h, I, J, K, L, N, i, O, P int32
	var Q, t, R, u, v, e, S, T, U, V, j, W, c, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, k, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq int64
	_, _, _, _, _, _ = ab, ad, af, ah, aj, al
	w = m.G0
	g = w - 208
	m.G0 = g
	b = Fn23532(m, g, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	l = 72
	n = l2 + l
	o = Fn26640(m, b+l, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	p = 136
	q = l2 + p
	r = Fn26640(m, b+p, q)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+28))
	s = m.T0[C].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+32))
	G = m.T0[F].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if uint32(G) <= uint32(s) {
		k = 1
		goto c
	}
	d = s
d:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I-h != 0 {
		goto e
	}
	i = 1
f:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	t = m.T0[Q].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = base.B2i32(O == h)
	if t != 0 {
		goto g
	}
	v = 1
h:
	if v == 0 {
		c = d
		goto b
	}
	if u == 0 {
		goto i
	}
	if t == 0 {
		goto j
	}
	c = d + 4
b:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+32))
	Z = m.T0[Y].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if uint32(c) < uint32(Z) {
		d = c
		goto d
	}
	k = i
c:
	ah = Fn26647(m, r)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn26647(m, o)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn23530(m, b)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		m.G0 = g + 208
		return k
	}
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = A
	ab = Fn23533(m, l2, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = ap
	ad = Fn26653(m, n, o)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn26653(m, q, r)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l2)+200)) = aq
	k = i
	goto c
e:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = m.T0[K].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, l1, l2, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = L
	goto f
g:
	v = u
	goto h
i:
	e = d + 4
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+32))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if uint32(U) <= uint32(e) {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == W {
		c = e
		goto b
	}
	if j <= h {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = j
	c = e
	goto b
}
func Fn24137(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var E, b, F, G, H, I, J, j, d, K, k, h, l, n, L, N int32
	var o, O, P, Q, R, p, S, q, r, s, t, e, T, U, V, W int32
	var X, Y, u, Z, aa, ab, ac, ad, ae, i, af, v, w, ag, ah, ai int32
	var aj int32
	var c, x, f, y, ak, al float64
	var z, A, g, B, C, D int64
	_, _, _, _, _ = O, aa, ac, ag, ai
	E = m.G0
	b = E - 160
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < F {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+36))
	c = m.T0[H].(func(*base.Module, int32, float64) float64)(m, l0, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn25718(m, c)
	a = m.M
	if J != 0 {
		goto f
	}
	x = float64(-1.8014398509481984e+16)
	if base.F64_lt(c, x) != 0 {
		f = x
		goto c
	}
	if base.F64_gt(c, float64(1.8014398509481984e+16)) == 0 {
		f = c
		goto c
	}
	f = float64(1.8014398509481984e+16)
c:
	j = base.F64_lt(f, float64(0))
	if j != 0 {
		goto g
	}
	y = f
h:
	z = base.I64_trunc_sat_f64_s(base.F64_floor(y))
	if j != 0 {
		goto i
	}
	A = z
j:
	g = A
k:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		e = l3
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if K == 0 {
		e = l3
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	l = h >> 5
	if h < 0 {
		goto l
	}
	n = l
m:
	ak = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	B = g * 10
	if base.F64_gt(ak, base.F64_convert_i64_s(B)) != 0 {
		goto n
	}
	q = h
	r = l
	s = k
o:
	if q < 0 {
		goto p
	}
	t = r
q:
	e = l3 - n + t
d:
	if base.F64_ne(c, base.F64_convert_i64_s(g)) != 0 {
		goto e
	}
	if d == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn24103(m, d, g, l2, T+e, l4, l5)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	m.G0 = b + 160
	return
a:
	return
f:
	g = 0
	goto k
g:
	y = base.F64_neg(f)
	goto h
i:
	A = 0 - z
	goto j
l:
	n = k
	goto m
n:
	C = B
r:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = 32
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(N)
	o = 0
	O = Fn26644(m, l2, l3+L, o, b, o, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn24103(m, d, 0, l2, Q+l3, l4, l5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	D = C * 10
	if base.F64_gt(al, base.F64_convert_i64_s(D)) != 0 {
		C = D
		goto r
	}
	p = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	q = p
	r = p >> 5
	s = S
	goto o
p:
	t = s
	goto q
e:
	if d != 0 {
		goto s
	}
	X = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+100)) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 24307284
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = Fn23175(m, b, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn23201(m, Y, u, b+96, l5)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn23181(m, u)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 0
	af = *(*int32)(unsafe.Add(a, uint32(b)+104))
	v = int32(*(*int16)(unsafe.Add(a, uint32(b)+100)))
	if v < i {
		goto t
	}
	w = v >> 5
u:
	ag = Fn26684(m, l2, ae+e, i, b+96, i, w)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn26647(m, b+96)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
s:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn24106(m, d, c, l2, V+e, l4, l5)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
t:
	w = af
	goto u
}
func Fn24373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, w, c, x, k, l, b, f, y, n, g, h, i, z, o, A int32
	var p, q, r, j, s, B, e, C, D, E, F, t, G, H, u, v int32
	d = 0
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if w <= d {
		goto c
	}
	v = d
d:
	return v
a:
	return l2<<8 | b<<13 | 197
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l2 <= c {
		goto e
	}
f:
	if c <= 524287 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	v = 0
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = 4
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b = d
	f = l + k
i:
	if b < c {
		goto j
	}
	n = 0
k:
	if n != x {
		goto b
	}
	if 524287 < uint32(b) {
		goto h
	}
	if l2 == 1 {
		goto a
	}
	g = 1
	h = l1 + k
	i = f
l:
	if g+b < c {
		goto m
	}
	o = d
n:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if o != A {
		goto b
	}
	p = 4
	q = g + 1
	if q != l2 {
		g = q
		h = h + p
		i = i + p
		goto l
	}
	goto a
b:
	r = b + 1
	if r != c-l2+1 {
		b = r
		f = f + 4
		goto i
	}
	goto f
j:
	y = *(*int32)(unsafe.Add(a, uint32(l+b<<2)))
	n = y
	goto k
m:
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	o = z
	goto n
g:
	if 0 < l2 {
		goto o
	}
p:
	return l2<<8 | c<<13 | 197
o:
	j = l1
	s = l2
q:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if -1 <= e {
		goto r
	}
s:
	D = Fn27028(m, l0+20, e+1, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto t
	}
	if D == 0 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = F
v:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(G+t<<2))) = B
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = H + 1
u:
	u = s - 1
	if u != 0 {
		j = j + 4
		s = u
		goto q
	}
	goto p
r:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e < C {
		t = e
		goto v
	}
	goto s
t:
	return 0
}
func Fn24437(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, N, O, P, Q, R, S, b, e, f, g, T, s, U, V, t int32
	var u, i, W, X, v, w, j, Y, Z, x, y, z, A, k, aa, B int32
	var l, C, D, ab, ac, E, F, ad, G, ae, c, af, ag, n, H, o int32
	var ah, ai, I, J, aj, p, ak, K, q, L, d, al, am, an, ao, ap int32
	var aq, ar, as, at, h, au, av, aw, ax, ay, az int32
	_ = ab
	r = 0
	N = m.G0
	m.G0 = N - 32
	O = m.G0
	if O < r {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if P <= 0 {
		goto n
	}
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < Q {
		goto b
	}
	if 1 < uint32(l1-259) {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+260)))
	if R != 0 {
		goto d
	}
	S = m.G0
	b = S - 48
	m.G0 = b
	e = l0 + 128
	f = 0
	g = Fn25527(m, b+12, f, f, f, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = 9355702
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	switch U {
	case 0:
		i = s
		goto e
	case 1:
		goto o
	case 2:
		goto p
	default:
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	az = m.G0
	m.G0 = az + 32
	return
n:
	if l1&-256 != 256 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = l1
	goto i
b:
	goto r
d:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if ar != 0 {
		goto b
	}
	switch l1 - 258 {
	case 0:
		goto f
	case 1:
		goto s
	case 2:
		goto t
	default:
		goto b
	}
a:
	return
u:
	if base.B2i32(Y == 0) == 0 {
		goto v
	}
	D = r
w:
	ab = Fn25523(m, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	F = Fn26784(m, E, D, b+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	G = Fn26786(m, F, 8528023, F, b+12)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = Fn26786(m, G, 8436984, G, b+12)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < ag {
		goto c
	}
	if c == 0 {
		goto c
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	H = b + 8
	o = b + 12
	if o != 0 {
		goto x
	}
y:
	d = 0
j:
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < al {
		goto c
	}
	if d == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if am < 2 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+261)) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+262)) = uint8(ao)
c:
	Fn26767(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.G0 = b + 48
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+260)) = uint8(aq)
	goto d
g:
	Y = Fn27948(m, i, j)
	a = m.M
	goto u
z:
	j = l0 + 147
	goto g
e:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	switch W {
	case 0:
		j = s
		goto g
	case 1:
		goto z
	case 2:
		goto A
	default:
		goto q
	}
o:
	i = g + 19
	goto e
p:
	V = *(*int32)(unsafe.Add(a, uint32(g)+28))
	t = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if t != 0 {
		goto B
	}
	u = 9355702
C:
	i = u
	goto e
B:
	u = t
	goto C
A:
	X = *(*int32)(unsafe.Add(a, uint32(e)+28))
	v = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if v != 0 {
		goto D
	}
	w = 9355702
E:
	j = w
	goto g
D:
	w = v
	goto E
v:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	switch Z {
	case 0:
		l = 9355702
		goto h
	case 1:
		goto F
	case 2:
		goto G
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	D = C
	goto w
h:
	C = l
	goto k
F:
	l = l0 + 147
	goto h
G:
	x = *(*int32)(unsafe.Add(a, uint32(e)+28))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y != 0 {
		l = y
		goto h
	}
	z = 9355702
	A = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if A != 0 {
		goto H
	}
	k = z
I:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aa == 64 {
		goto J
	}
	B = k
K:
	C = B
	goto k
H:
	k = A
	goto I
J:
	B = z
	goto K
x:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 0 < ah {
		d = n
		goto j
	}
	if c != 0 {
		goto L
	}
	L = 1
M:
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	goto y
L:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if I&-268435456 == -536870912 {
		goto N
	}
	K = 0
	q = n
O:
	if H != 0 {
		goto P
	}
Q:
	if q != 0 {
		d = q
		goto j
	}
	L = 17
	goto M
N:
	J = I & 268435455
	if J != 0 {
		goto R
	}
	p = 24325656
S:
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	K = ak
	q = p + 4
	goto O
R:
	aj = *(*int32)(unsafe.Add(a, uint32(ai+20)+4))
	p = aj + J<<2
	goto S
P:
	*(*int32)(unsafe.Add(a, uint32(H))) = K
	goto Q
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	h = Fn25339(m, l0+128, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = h
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	if av <= 0 {
		goto b
	}
	if h != 0 {
		goto T
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = 0
	goto b
t:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+262)))
	if at == 0 {
		goto b
	}
	goto f
s:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+261)))
	if as != 0 {
		goto f
	}
	goto b
T:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	m.T0[ax].(func(*base.Module, int32))(m, h)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn24525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, G, b, H, d, I, J, K, g, L, N, r, O, s, t, P int32
	var Q, u, R, v, w, S, T, U, V, x, c, W, h, i, X, y int32
	var e, Y, f, j, Z, n, o, z, k, A, aa, B, ab, C, p, ac int32
	var l, ad, D, E int32
	var F int64
	_, _ = P, U
	q = 0
	G = m.G0
	b = G - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 4294967295
	H = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+36)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23934656
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	d = Fn25700(m, l1, l2, l3, q, b+44)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 0 < J {
		goto b
	}
	if l3 != d {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
	E = d
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = E
b:
	m.G0 = b + 48
	return l0
a:
	return 0
c:
	g = l0 + 32
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if L&1 != 0 {
		goto j
	}
k:
	r = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l0)+36)))
	if s < r {
		goto l
	}
	t = s >> 5
m:
	P = Fn26644(m, g, r, t, l2, 0, (d-l2)>>1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(u)
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	v = int32(*(*int16)(unsafe.Add(a, uint32(l0)+36)))
	if v < u {
		goto n
	}
	w = v >> 5
o:
	S = Fn25670(m, b+8, w, b+44)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto p
	}
q:
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if x != 0 {
		goto r
	}
s:
	B = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if B < ab {
		goto b
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+36)))
	p = base.I32_extend16_s(C)
	if C&17 != 0 {
		l = B
		goto d
	}
	if p&2 != 0 {
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	l = ac
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if p < 0 {
		goto u
	}
	D = p >> 5
v:
	E = l + D<<1
	goto i
g:
	if l3 != 0 {
		goto c
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if K != 0 {
		goto c
	}
	goto h
j:
	N = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(N)
	goto k
l:
	t = O
	goto m
n:
	w = R
	goto o
p:
	U = Fn25700(m, l1, d, l3, b+8, b+44)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto q
r:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = (W - x) >> 1
	if h < -1 {
		goto e
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if i&16 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = i & 2
	if y != 0 {
		goto w
	}
	e = X
x:
	if h == -1 {
		goto y
	}
	if h < e {
		goto z
	}
	z = e
A:
	k = z
B:
	if k <= 1023 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	A = i | -32
D:
	aa = A & 65519
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aa)
e:
	goto s
w:
	e = 29
	goto x
y:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if y != 0 {
		goto E
	}
	f = Y
F:
	if e <= 0 {
		o = f
		goto f
	}
	j = f
G:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if Z == 0 {
		o = j
		goto f
	}
	n = j + 2
	if uint32(n) < uint32(f+e<<1) {
		j = n
		goto G
	}
	o = n
f:
	k = (o - f) >> 1
	goto B
E:
	f = c + 6
	goto F
z:
	z = h
	goto A
C:
	A = i&31 | k<<5
	goto D
t:
	l = l0 + 38
	goto d
u:
	D = ad
	goto v
}
func Fn25018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, G, b, H, s, t, k, u, I, J, c, h, K, l, L, N int32
	var O, P, e, n, v, Q, R, S, T, U, V, W, w, X, d, i int32
	var Y, o, Z, aa, ab, ac, f, p, x, ad, ae, af, ag, ah, ai, aj int32
	var ak, y, al, z, am, A, q, an, r, B, C, ao, D, ap, aq, E int32
	var ar, g, as, at, au, av, F int32
	_, _, _, _, _, _ = S, U, af, ah, as, au
	j = 0
	G = m.G0
	b = G - 224
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l0)+3136))
	if H == 15 {
		goto g
	}
	F = 1
h:
	m.G0 = b + 224
	return F
g:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = s
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(t)
	k = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+3116))
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J + l1<<1
	c = b + 28
	h = l2 - l1
	K = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	l = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if l == s {
		goto i
	}
	if h < -1 {
		goto c
	}
	if 1&base.B2i32(h == -1) != 0 {
		goto c
	}
	if h != -1 {
		e = h
		n = 8
		goto j
	}
	O = Fn26892(m, l)
	a = m.M
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	e = O
	n = P
j:
	if e <= 1023 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	v = n | -32
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 0
d:
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = m.T0[R].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, c, b+156, b+220)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn26647(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	w = *(*int32)(unsafe.Add(a, uint32(l0)+3116))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	d = b + 28
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	o = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if o == 0 {
		goto m
	}
	if i < -1 {
		goto e
	}
	if 1&base.B2i32(i == -1) != 0 {
		goto e
	}
	if i != -1 {
		f = i
		p = 8
		goto n
	}
	ab = Fn26892(m, o)
	a = m.M
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	f = ab
	p = ac
n:
	if f <= 1023 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	x = p | -32
p:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f + 0
f:
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, d, b+92, b+220)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn26647(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if 0 < ak {
		g = j
		goto b
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+160)))
	if y&1 != 0 {
		goto q
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+96)))
	if z&1 != 0 {
		g = j
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+164))
	A = base.I32_extend16_s(y)
	if A < 0 {
		goto r
	}
	q = A >> 5
s:
	an = *(*int32)(unsafe.Add(a, uint32(b)+100))
	r = base.I32_extend16_s(z)
	if r < 0 {
		goto t
	}
	B = r >> 5
u:
	if q != B {
		g = j
		goto b
	}
	C = b + 156
	ao = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r&2 != 0 {
		goto v
	}
	D = ao
w:
	ap = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	if aq&2 != 0 {
		goto x
	}
	E = ap
y:
	ar = Fn27942(m, E, D, q<<1)
	a = m.M
	g = base.B2i32(base.B2i32(ar == 0) != 0)
b:
	as = Fn26647(m, b+92)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn26647(m, b+156)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	F = g & 1
	goto h
i:
	L = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(L)
	goto d
c:
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(N)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto d
k:
	v = n&31 | e<<5
	goto l
a:
	return 0
m:
	Z = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(Z)
	goto f
e:
	aa = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aa)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto f
o:
	x = p&31 | f<<5
	goto p
q:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(b)+96)))
	g = al
	goto b
r:
	q = am
	goto s
t:
	B = an
	goto u
v:
	D = b + 98
	goto w
x:
	E = b + 162
	goto y
}
func Fn25100(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, N, u, O, v, w, P, Q, R, x, g, c, h, S, T, U int32
	var i, V, y, z, d, A, B, e, C, j, b, W, D, X, E, Y int32
	var F, Z, G, k, l, n, f, o, H, I, p, q, J, aa, K, r int32
	var L, s int32
	t = 0
	N = m.G0
	u = N - 80
	m.G0 = u
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t < O {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = v
	w = Fn25405(m, v<<2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = w
	if w == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < Q {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if R == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if 0 < x {
		goto f
	}
	d = x
g:
	if d <= 0 {
		goto h
	}
	A = d & 3
	B = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	e = 0
	if 4 <= uint32(d) {
		goto i
	}
	H = e
	I = e
j:
	p = I
	q = B + H<<2
	J = A
k:
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	K = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	if p < K {
		goto l
	}
	r = p
m:
	L = J - 1
	if L != 0 {
		p = r
		q = q + 4
		J = L
		goto k
	}
	s = r
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = s
a:
	m.G0 = u + 80
	return
d:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto a
f:
	g = 0
	c = t
n:
	h = 0
	if c < h {
		i = h
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if S <= c {
		i = h
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T+c<<2)))
	i = U
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(V+g))) = i
	y = c + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if y < z {
		g = g + 4
		c = y
		goto n
	}
	d = z
	goto g
h:
	s = 0
	goto b
i:
	C = e
	j = e
	b = B
o:
	W = *(*int32)(unsafe.Add(a, uint32(b+12)))
	D = *(*int32)(unsafe.Add(a, uint32(W)+72))
	X = *(*int32)(unsafe.Add(a, uint32(b+8)))
	E = *(*int32)(unsafe.Add(a, uint32(X)+72))
	Y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	F = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(Z)+72))
	if j < G {
		goto p
	}
	k = j
q:
	if k < F {
		goto r
	}
	l = k
s:
	if l < E {
		goto t
	}
	n = l
u:
	if n < D {
		goto v
	}
	f = n
w:
	o = C + 4
	if d&2147483644 != o {
		C = o
		j = f
		b = b + 16
		goto o
	}
	if A == 0 {
		s = f
		goto b
	}
	H = o
	I = f
	goto j
p:
	k = G
	goto q
r:
	l = F
	goto s
t:
	n = E
	goto u
v:
	f = D
	goto w
l:
	r = K
	goto m
}
func Fn25381(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, l, c, x, y, z, A, B, C, D, n, o, p, E, h int32
	var F, i, q, j, e, k, r, d, f, G, H, I, s, g, J, K int32
	var t, u, L, v int32
	w = m.G0
	b = w - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = l - l1
	if c <= 191 {
		goto c
	}
	if uint32(c) <= 12287 {
		goto d
	}
	if uint32(c) <= 917503 {
		goto e
	}
	if uint32(c) < 16777216 {
		goto f
	}
	D = int32(uint32(c) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(D)
	n = b + 13
	o = 255
	p = 3
g:
	E = int32(uint32(c) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(o)
	h = p
h:
	F = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b+11+h))) = uint8(F)
	i = h + 1
i:
	*(*uint8)(unsafe.Add(a, uint32(i+(b+11)))) = uint8(c)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q == 0 {
		goto a
	}
	j = i + 1
	e = j + l
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k < e {
		goto j
	}
	t = k
	u = q
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if j == 0 {
		goto a
	}
	base.MemoryCopy(m, u+(t-e), b+11, j)
a:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = L
l:
	m.G0 = b + 16
	return v
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+60))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		v = z
		goto l
	}
b:
	return 0
d:
	B = int32(uint32(c)>>8) | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(B)
	i = 1
	goto i
e:
	C = int32(uint32(c)>>16) | 240
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(C)
	h = 1
	goto h
f:
	n = b + 12
	o = 254
	p = 2
	goto g
j:
	r = k
m:
	d = r << 1
	if d <= e {
		r = d
		goto m
	}
	f = Fn25405(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if f == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g != 0 {
		goto o
	}
p:
	Fn25407(m, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	t = d
	u = f
	goto k
n:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn25407(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto a
o:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	base.MemoryCopy(m, f+(d-g), s+(J-g), g)
	goto p
}
func Fn25514(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, k, c, b, p, f, q, l, r, g, d, s, t, h, u, v int32
	var n, w, i, e, x, y, z, A, j, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q int32
	var R int64
	o = m.G0
	k = 16
	c = o - k
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	b = Fn25405(m, k)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	l = c + 12
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 < r {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		goto c
	}
	d = Fn27955(m, g)
	a = m.M
	if d == 0 {
		goto f
	}
	Fn24872(m, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = Fn25405(m, d+1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if h == 0 {
		goto b
	}
	if d != 0 {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(v+d))) = uint8(n)
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if w == n {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if i == 0 {
		goto c
	}
	e = Fn27955(m, i)
	a = m.M
	if e == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn24872(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = Fn25405(m, e+1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if j == 0 {
		goto b
	}
	if e != 0 {
		goto j
	}
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(C+e))) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E != 0 {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l))) = 7
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < F {
		goto l
	}
	L = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(L)
	N = *(*int32)(unsafe.Add(a, uint32(l1)+9))
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = N
	R = *(*int64)(unsafe.Add(a, uint32(l1)+1))
	*(*int64)(unsafe.Add(a, uint32(l0)+1)) = R
	O = *(*int32)(unsafe.Add(a, uint32(l1)+13))
	*(*int32)(unsafe.Add(a, uint32(l0)+13)) = O
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+17)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+19))
	*(*int32)(unsafe.Add(a, uint32(l0)+19)) = Q
d:
	m.G0 = c + 16
	return
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto d
f:
	Fn24872(m, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto b
g:
	base.MemoryCopy(m, h, g, d)
	goto h
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn24872(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
j:
	base.MemoryCopy(m, j, i, e)
	goto k
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn24872(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn24872(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn24872(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn25591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, q, b, g, i, j, r, k, l, s, n, t, c, o, u, p int32
	var v, w, e, x, y, z, A, B, C, D, E, F, G, f, H, I int32
	var J, K, L, h, N, O, P, Q, R int32
	_, _ = C, K
	d = 0
	q = m.G0
	b = q - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l4
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	g = int32(*(*int8)(unsafe.Add(a, uint32(l4))))
	if uint32((g-48)&255) <= 9 {
		goto d
	}
	l = g - 65
	if 25 < uint32(l) {
		c = d
		goto a
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(l4)+1)))
	n = s - 65
	if 25 < uint32(n) {
		c = d
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	if t != 0 {
		c = d
		goto a
	}
	c = l*26 + n + 1001
a:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	u = *(*int32)(unsafe.Add(a, uint32(l6)))
	if o < u {
		goto c
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 33
	v = Fn25400(m, b+24, l1, l6)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	e = b + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	if l2 == 0 {
		goto e
	}
	x = Fn27955(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
f:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = Fn25397(m, v, y, z, l6)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = Fn25400(m, A, 0, l6)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	F = Fn25400(m, b+24, l1, l6)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	f = b + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = l3
	if l3 == 0 {
		goto g
	}
	H = Fn27955(m, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = H
h:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = Fn25397(m, F, I, J, l6)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	h = Fn25393(m, b+24, l6)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	O = *(*int32)(unsafe.Add(a, uint32(l6)))
	if O <= 0 {
		goto i
	}
j:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if P == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn25407(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
c:
	m.G0 = b + 80
	return
d:
	i = int32(*(*int8)(unsafe.Add(a, uint32(l4)+1)))
	if uint32((i-58)&255) < 246 {
		c = d
		goto a
	}
	j = int32(*(*int8)(unsafe.Add(a, uint32(l4)+2)))
	if uint32((j-58)&255) < 246 {
		c = d
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+3)))
	if r != 0 {
		c = d
		goto a
	}
	k = 10
	c = (g*k+i)*k + j - 5327
	goto a
b:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h + E
	goto j
}
func Fn26059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, q, r, i, s, t, u, c, v, j, k, l, n, o, w, p int32
	var d, e, b, f, g int32
	h = 0
	if l3 == h {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < q {
		g = h
		goto a
	}
	if 0 <= l2 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	return 0
e:
	return 0
a:
	return g
d:
	if uint32(l0) <= 55295 {
		goto h
	}
	if uint32(l0) <= 65535 {
		goto i
	}
	if 1114111 < uint32(l0) {
		c = 6052
		goto b
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[105]))))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+t<<1)+uint32(_consts[106]))))
	c = l0&31 + u<<2
b:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[106]))))
	j = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[107])))
	k = 1023
	l = j & k
	n = j & 4095
	if uint32(n) <= uint32(k) {
		goto j
	}
	o = l << 1
	if 3072 <= uint32(n) {
		goto k
	}
	p = o + 24133776
l:
	d = p
	e = l1
	b = 1
m:
	f = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	if b-1 < l2 {
		goto n
	}
	if 0 <= f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	g = b
	goto a
f:
	if l1 != 0 {
		goto d
	}
	if l2 == 0 {
		goto d
	}
	goto g
h:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[106]))))
	c = l0&31 + r<<2
	goto b
i:
	if uint32(l0) < 56320 {
		goto o
	}
	i = 0
p:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+i)+uint32(_consts[106]))))
	c = l0&31 + s<<2
	goto b
o:
	i = 640
	goto p
j:
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = l
		return 1
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	return 1
k:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[108]))))
	p = w<<1 + 24133776
	goto l
c:
	d = d + 2
	e = e + 4
	b = b + 1
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = f & 32767
	if f < 0 {
		g = b
		goto a
	}
	goto c
	goto c
}
func Fn26428(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, u, i, j, k, v, f, l, e, n, w, x, o, p, y int32
	var q, c, r, g, z, h, s, A, B, t, C, D, E int32
	_ = w
	d = m.G0
	b = d + -64
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < u {
		goto e
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d + -47
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k != 0 {
		goto f
	}
g:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
a:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if C == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25407(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
b:
	m.G0 = b - -64
	return
e:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	goto b
h:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	goto a
i:
	c = d + -56
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(z)
	h = d + -47
	if h == r {
		goto j
	}
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(c))) = h
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	goto a
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = v
	l = k
k:
	e = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(base.B2i32(uint32((e&223-65)&255) < 26) == 0)&base.B2i32(10 <= uint32((e-48)&255)) != 0 {
		goto h
	}
	if uint32((e-65)&255) < 26 {
		goto l
	}
	n = e
m:
	w = Fn25400(m, d+-56, n, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	o = 1
	p = l - o
	if p != 0 {
		f = f + o
		l = p
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y != 0 {
		goto i
	}
	goto g
l:
	n = e | 32
	goto m
c:
	return
j:
	s = l0 + 9
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	if g == 0 {
		goto d
	}
	base.MemoryCopy(m, s, h, g)
	goto d
}
func Fn26485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, s, b, t, u, i, c, j, d, v, w, L, e, k, x, y int32
	var N, l, z, O, A, B, C, P, f, D, E, n, g, o, p, F int32
	var Q, R, G, H, I, q, J, K, h int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = l3 - r + 1
	if s < l2 {
		goto c
	}
	b = s
d:
	t = l4 - r
	if b <= t {
		goto e
	}
f:
	return
c:
	b = l2
	goto d
e:
	u = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = b
	j = b<<(uint(u)%32) + l1 + 2
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = 1
	w = l1 + c<<(uint(v)%32)
	L = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	e = c + v
	k = j
	x = L
	y = e
h:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	l = N + x*37
	z = y + 1
	if z < d+c {
		k = k + 2
		x = l
		y = z
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = l << (uint(O) % 32)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = 1
	P = base.I32_rem_u_s(l, B-C)
	f = P + C
	D = *(*int32)(unsafe.Add(a, uint32(i+f<<2)))
	if D == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = D
	g = f
j:
	if n&(E^-1) != A {
		goto a
	}
	if 0 < d {
		goto k
	}
	if d == 0 {
		h = g
		goto b
	}
a:
	q = base.I32_rem_s(g+f, B)
	J = *(*int32)(unsafe.Add(a, uint32(i+q<<2)))
	if J != 0 {
		n = J
		g = q
		goto j
	}
	K = q
l:
	h = K ^ -1
b:
	if h < 0 {
		goto m
	}
n:
	if e != t+u {
		c = e
		j = j + 2
		goto g
	}
	goto f
i:
	K = f
	goto l
k:
	o = l1 + n&E<<1 - 2
	p = w
	F = d + 1
o:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if Q != R {
		goto a
	}
	G = 2
	H = 1
	I = F - H
	if H < I {
		o = o + G
		p = p + G
		F = I
		goto o
	}
	h = g
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(i+(h^-1)<<2))) = int32(int64(e) | int64(A))
	goto n
}
func Fn26733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, aJ, b, aK, V, aL, aM, aN, aO, aP, aQ, aR, t, u, aS, W int32
	var aT, A, X, aU, B, C, aV, D, f, Y, j, v, Z, aW, w, aa int32
	var c, ab, aX, ac, aY, aZ, a0, k, l, ad, h, ae, d, af, ag, E int32
	var ah, ai, aj, ak, a1, al, a2, a3, F, am, an, ao, a4, ap, a5, a6 int32
	var n, aq, g, a7, G, a8, ar, as, x, a9, ba, at, H, bb, e, bc int32
	var o, i, I, au, av, aw, ax, ay, az, aA, J, aB, aC, K, aD, bd int32
	var p, L, aE, be, q, bf, N, O, P, aF, Q, aG, aH, R, aI, S int32
	var T, y, U, r, s, bg, bh int32
	_ = bg
	z = 0
	aJ = m.G0
	b = aJ - 192
	m.G0 = b
	aK = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+132)) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	V = Fn25622(m, b+124)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if 0 < aM {
		s = z
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(V)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+28))
	aP = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, V, l1, b+128)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto g
	}
	if aP != 0 {
		goto p
	}
	if l1 < 0 {
		s = z
		goto b
	}
	c = l1
k:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if uint32(c) <= 55295 {
		goto q
	}
	if uint32(c) <= 65535 {
		goto r
	}
	if 1114111 < uint32(c) {
		k = 3596
		goto c
	}
	if 919551 < uint32(c) {
		k = 13540
		goto c
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[109]))))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+aZ<<1)+uint32(_consts[110]))))
	k = c&31 + a0<<2
c:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[110]))))
	if l&8 == 0 {
		goto s
	}
	ad = int32(uint32(l)>>3) & 8190
	h = ad + 24075186
	ae = int32(*(*int16)(unsafe.Add(a, uint32(ad)+uint32(_consts[111]))))
	d = ae & 65535
	if ae < 0 {
		goto t
	}
	if d&128 == 0 {
		goto h
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d&127)+uint32(_consts[112]))))
	ag = 2
	if d&256 != 0 {
		goto u
	}
	E = h + af<<1
v:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	ai = int32(uint32(ah)>>4) & 15
	if ai == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E + ah&15<<1 + 2
	g = ai
a:
	s = base.B2i32(0 <= g)
b:
	bg = Fn26647(m, b+128)
	a = m.M
	bh = m.ExcPending
	if bh == 0 {
		m.G0 = b + 192
		return s
	}
g:
	return 0
i:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ar = base.I32_extend16_s(w)
	if ar < 0 {
		goto w
	}
	as = ar >> 5
x:
	x = Fn26872(m, 1, b, 62, G, as, 18107, b+124)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if 0 < ba {
		s = aa
		goto b
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b)+132)))
	H = base.I32_extend16_s(at)
	if at&17 != 0 {
		e = 0
		goto l
	}
	if H&2 != 0 {
		e = b + 134
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	e = bb
l:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if H < 0 {
		goto y
	}
	o = H >> 5
z:
	i = 0
	if e == i {
		r = i
		goto d
	}
	if o < -1 {
		r = i
		goto d
	}
	if b == 0 {
		r = i
		goto d
	}
	if x < -1 {
		r = i
		goto d
	}
	if x&o < 0 {
		goto A
	}
	if o < 0 {
		goto B
	}
	p = o
C:
	if x < 0 {
		goto D
	}
	q = x
E:
	bf = base.B2i32(p < q)
	N = base.B2i32(q < p) - bf
	if e == b {
		y = N
		goto j
	}
	if p < q {
		goto F
	}
	O = q
G:
	if O == 0 {
		y = N
		goto j
	}
	P = b
	aF = O << 1
	Q = e
H:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if aG == aH {
		goto I
	}
	S = aH
	T = aG
m:
	y = T&65535 - S
j:
	U = y
n:
	r = U
d:
	s = base.B2i32(r != 0)
	goto b
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	G = a7
	goto i
p:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+136))
	t = int32(*(*int16)(unsafe.Add(a, uint32(b)+132)))
	if t < 0 {
		goto K
	}
	u = t >> 5
L:
	if u == 1 {
		goto M
	}
	if u <= 2 {
		goto N
	}
	w = t
O:
	aa = 0
	if w&17 != 0 {
		G = aa
		goto i
	}
	if w&2 == 0 {
		goto J
	}
	G = b + 134
	goto i
K:
	u = aR
	goto L
M:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if t&2 != 0 {
		goto P
	}
	W = aS
Q:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	c = aT
	goto k
P:
	W = b + 134
	goto Q
N:
	A = b + 128
	X = 0
	aU = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(A)+4)))
	if B < X {
		goto R
	}
	C = B >> 5
S:
	if uint32(C) <= uint32(X) {
		j = 65535
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if B&2 != 0 {
		goto T
	}
	D = aV
U:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(D+0))))
	if f&63488 != 55296 {
		j = f
		goto e
	}
	if f&1024 == 0 {
		goto V
	}
	j = f
e:
	v = j
W:
	if 0 <= v {
		goto X
	}
Y:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+132)))
	w = aW
	goto O
R:
	C = aU
	goto S
T:
	D = b + 134
	goto U
V:
	if 1 == C {
		j = f
		goto e
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(D+2))))
	if Y&64512 != 56320 {
		j = f
		goto e
	}
	v = f<<10 + Y - 56613888
	goto W
X:
	if uint32(v) < 65536 {
		goto Z
	}
	Z = 2
aa:
	if u == Z {
		c = v
		goto k
	}
	goto Y
Z:
	Z = 1
	goto aa
ab:
	g = c ^ -1
	goto a
f:
	if n == c {
		goto ac
	}
	aq = ab
ad:
	g = aq ^ n
	goto a
q:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[110]))))
	k = c&31 + aX<<2
	goto c
r:
	if uint32(c) < 56320 {
		goto ae
	}
	ac = 0
af:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+ac)+uint32(_consts[110]))))
	k = c&31 + aY<<2
	goto c
ae:
	ac = 640
	goto af
s:
	if l&2 == 0 {
		n = c
		goto f
	}
	n = c + base.I32_extend16_s(l)>>7
	goto f
h:
	if d&512 != 0 {
		goto ag
	}
	if l&2 == 0 {
		goto o
	}
	if d&16 == 0 {
		goto o
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d&15)+uint32(_consts[112]))))
	ak = 0
	if d&256 == ak {
		goto ah
	}
	al = h + aj<<2
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(al)+2)))
	F = a2<<16 | a3
ai:
	if d&1024 != 0 {
		goto aj
	}
	am = F
ak:
	g = am + c
	goto a
t:
	if c == 73 {
		goto al
	}
	if c != 304 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 24073536
	g = 2
	goto a
al:
	g = 105
	goto a
u:
	E = h + af<<(uint(ag)%32) + ag
	goto v
ag:
	g = c ^ -1
	goto a
o:
	if d&2 != 0 {
		goto am
	}
	if d&1 == 0 {
		goto ab
	}
	an = 0
an:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(an)%32))^int64(int32(-1)))&d)+uint32(_consts[112]))))
	if d&256 == 0 {
		goto ao
	}
	ap = h + ao<<2
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+2)))
	n = a5<<16 | a6
	goto f
ah:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(h+aj<<1))))
	F = a1
	goto ai
aj:
	am = ak - F
	goto ak
am:
	an = 1
	goto an
ao:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(h+ao<<1))))
	n = a4
	goto f
ac:
	aq = -1
	goto ad
w:
	as = a8
	goto x
y:
	o = bc
	goto z
A:
	if e == b {
		U = 0
		goto n
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if I != au {
		S = au
		T = I
		goto m
	}
	av = b
	aw = e
	ax = I
ap:
	ay = 0
	if ax&65535 == ay {
		U = ay
		goto n
	}
	az = 2
	aA = aw + az
	J = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	aB = av + az
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	if J == aC {
		av = aB
		aw = aA
		ax = J
		goto ap
	}
	S = aC
	T = J
	goto m
B:
	K = i
aq:
	aD = K + 2
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(e+K))))
	if bd != 0 {
		K = aD
		goto aq
	}
	p = (aD - 2) >> 1
	goto C
D:
	L = 0
ar:
	aE = L + 2
	be = int32(*(*uint16)(unsafe.Add(a, uint32(b+L))))
	if be != 0 {
		L = aE
		goto ar
	}
	q = (aE - 2) >> 1
	goto E
F:
	O = p
	goto G
I:
	R = 2
	aI = aF - R
	if aI != 0 {
		P = P + R
		aF = aI
		Q = Q + R
		goto H
	}
	y = N
	goto j
}
func Fn26926(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, j, k, l, d, r, s, g, t, n, u, v, f, w, x, y int32
	var o, z, A, b, B, h, C, p, i, e int32
	var c int64
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < q {
		e = l0
		goto a
	}
	if l0 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s != 878368812 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g&4 == 0 {
		f = g
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = *(*int32)(unsafe.Add(a, uint32(t)+48))
	if n == 0 {
		f = g
		goto d
	}
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = v
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f & -5
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l1 <= w {
		b = l0
		goto c
	}
	if f&2 != 0 {
		goto g
	}
h:
	o = Fn25405(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = o
	if o == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A | 2
	b = l0
c:
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < B {
		e = b
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = c
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C | 4
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == h {
		e = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i <= 0 {
		e = b
		goto a
	}
	if i == 0 {
		e = b
		goto a
	}
	base.MemoryFill(m, p, int32(0), i)
	e = b
a:
	return e
e:
	j = 0
	if j < l1 {
		goto j
	}
	k = j
k:
	l = k + 112
	d = Fn25405(m, l)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if d != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return 0
j:
	k = l1
	goto k
b:
	return 0
l:
	base.MemoryCopy(m, d, int32(24328224), int32(112))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	if l <= 0 {
		b = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = d + 112
	b = d
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return l0
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Fn25407(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return l0
}
func Fn27381(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bH, k, l, H, n, o, y, T, bI, p, U, bJ, V, h, b, e int32
	var W, X, Y, bK, bL, Z, bM, aa, bN, bO, ab, ac, bP, bQ, ad, bR int32
	var I, ae, J, af, bS, ag, bT, ah, ai, aj, ak, bU, al, bV, am, bW int32
	var an, bX, bY, ao, ap, bZ, b0, aq, b1, ar, as, q, K, r, s, z int32
	var at, b2, t, au, b3, av, i, c, f, aw, ax, ay, b4, b5, az, b6 int32
	var aA, b7, b8, aB, aC, b9, ca, aD, cb, L, aE, N, aF, cc, aG, cd int32
	var aH, aI, aJ, aK, ce, aL, cf, aM, cg, aN, ch, ci, aO, aP, cj, ck int32
	var aQ, cl, aR, A, B, aS, aT, C, cm, cn, co, aU, aV, cp, cq, cr int32
	var aW, aX, cs, ct, cu, aY, aZ, cv, cw, cx, a0, a1, u, O, v, w int32
	var D, a2, cy, x, a3, cz, a4, j, d, g, a5, a6, a7, cA, cB, a8 int32
	var cC, a9, cD, cE, ba, bb, cF, cG, bc, cH, P, bd, Q, be, cI, bf int32
	var cJ, bg, bh, bi, bj, cK, bk, cL, bl, cM, bm, cN, cO, bn, bo, cP int32
	var cQ, bp, cR, bq, E, F, br, bs, G, cS, cT, cU, bt, bu, cV, cW int32
	var cX, bv, bw, cY, cZ, c0, bx, by, c1, c2, c3, bz, R, S, bA, bB int32
	var bC, bD, c4, bE, bF, c5, bG int32
	bH = m.G0
	k = bH - 512
	m.G0 = k
	l = 0
	H = 24422704
	for {
		n = l0 + l
		o = l2 + l
		y = 2
		T = o + y
		bI = int32(*(*int16)(unsafe.Add(a, uint32(T))))
		p = l1 + l
		U = p + y
		bJ = int32(*(*int16)(unsafe.Add(a, uint32(U))))
		V = bI * bJ
		h = -218038272
		b = 16
		e = -3329
		W = int32(*(*int16)(unsafe.Add(a, uint32(H))))
		X = (V*h>>(uint(b)%32)*e + V) >> (uint(b) % 32) * W
		Y = int32(uint32(X*h>>(uint(b)%32)*e+X) >> (uint(b) % 32))
		*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(Y)
		bK = int32(*(*int16)(unsafe.Add(a, uint32(o))))
		bL = int32(*(*int16)(unsafe.Add(a, uint32(p))))
		Z = bK * bL
		bM = Y + int32(uint32(Z*h>>(uint(b)%32)*e+Z)>>(uint(b)%32))
		*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bM)
		aa = n + y
		bN = int32(*(*int16)(unsafe.Add(a, uint32(T))))
		bO = int32(*(*int16)(unsafe.Add(a, uint32(p))))
		ab = bN * bO
		ac = int32(uint32(ab*h>>(uint(b)%32)*e+ab) >> (uint(b) % 32))
		*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(ac)
		bP = int32(*(*int16)(unsafe.Add(a, uint32(o))))
		bQ = int32(*(*int16)(unsafe.Add(a, uint32(U))))
		ad = bP * bQ
		bR = int32(uint32(ad*h>>(uint(b)%32)*e+ad)>>(uint(b)%32)) + ac
		*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(bR)
		I = 4
		ae = n + I
		J = 6
		af = o + J
		bS = int32(*(*int16)(unsafe.Add(a, uint32(af))))
		ag = p + J
		bT = int32(*(*int16)(unsafe.Add(a, uint32(ag))))
		ah = bS * bT
		ai = W * ((ah*h>>(uint(b)%32)*e + ah) >> (uint(b) % 32))
		aj = int32(uint32(ai*218038272>>(uint(b)%32)*e-ai) >> (uint(b) % 32))
		*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(aj)
		ak = o + I
		bU = int32(*(*int16)(unsafe.Add(a, uint32(ak))))
		al = p + I
		bV = int32(*(*int16)(unsafe.Add(a, uint32(al))))
		am = bU * bV
		bW = aj + int32(uint32(am*h>>(uint(b)%32)*e+am)>>(uint(b)%32))
		*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(bW)
		an = n + J
		bX = int32(*(*int16)(unsafe.Add(a, uint32(af))))
		bY = int32(*(*int16)(unsafe.Add(a, uint32(al))))
		ao = bX * bY
		ap = int32(uint32(ao*h>>(uint(b)%32)*e+ao) >> (uint(b) % 32))
		*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(ap)
		bZ = int32(*(*int16)(unsafe.Add(a, uint32(ak))))
		b0 = int32(*(*int16)(unsafe.Add(a, uint32(ag))))
		aq = bZ * b0
		b1 = int32(uint32(aq*h>>(uint(b)%32)*e+aq)>>(uint(b)%32)) + ap
		*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(b1)
		ar = l + 8
		if ar != 512 {
			l = ar
			H = H + y
			continue
		}
		break
		break
	}
	as = 512
	q = 0
	K = 24422704
	for {
		r = k + q
		s = l2 + as + q
		z = 2
		at = s + z
		b2 = int32(*(*int16)(unsafe.Add(a, uint32(at))))
		t = l1 + as + q
		au = t + z
		b3 = int32(*(*int16)(unsafe.Add(a, uint32(au))))
		av = b2 * b3
		i = -218038272
		c = 16
		f = -3329
		aw = int32(*(*int16)(unsafe.Add(a, uint32(K))))
		ax = (av*i>>(uint(c)%32)*f + av) >> (uint(c) % 32) * aw
		ay = int32(uint32(ax*i>>(uint(c)%32)*f+ax) >> (uint(c) % 32))
		*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(ay)
		b4 = int32(*(*int16)(unsafe.Add(a, uint32(s))))
		b5 = int32(*(*int16)(unsafe.Add(a, uint32(t))))
		az = b4 * b5
		b6 = ay + int32(uint32(az*i>>(uint(c)%32)*f+az)>>(uint(c)%32))
		*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(b6)
		aA = r + z
		b7 = int32(*(*int16)(unsafe.Add(a, uint32(at))))
		b8 = int32(*(*int16)(unsafe.Add(a, uint32(t))))
		aB = b7 * b8
		aC = int32(uint32(aB*i>>(uint(c)%32)*f+aB) >> (uint(c) % 32))
		*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(aC)
		b9 = int32(*(*int16)(unsafe.Add(a, uint32(s))))
		ca = int32(*(*int16)(unsafe.Add(a, uint32(au))))
		aD = b9 * ca
		cb = int32(uint32(aD*i>>(uint(c)%32)*f+aD)>>(uint(c)%32)) + aC
		*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(cb)
		L = 4
		aE = r + L
		N = 6
		aF = s + N
		cc = int32(*(*int16)(unsafe.Add(a, uint32(aF))))
		aG = t + N
		cd = int32(*(*int16)(unsafe.Add(a, uint32(aG))))
		aH = cc * cd
		aI = aw * ((aH*i>>(uint(c)%32)*f + aH) >> (uint(c) % 32))
		aJ = int32(uint32(aI*218038272>>(uint(c)%32)*f-aI) >> (uint(c) % 32))
		*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(aJ)
		aK = s + L
		ce = int32(*(*int16)(unsafe.Add(a, uint32(aK))))
		aL = t + L
		cf = int32(*(*int16)(unsafe.Add(a, uint32(aL))))
		aM = ce * cf
		cg = aJ + int32(uint32(aM*i>>(uint(c)%32)*f+aM)>>(uint(c)%32))
		*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(cg)
		aN = r + N
		ch = int32(*(*int16)(unsafe.Add(a, uint32(aF))))
		ci = int32(*(*int16)(unsafe.Add(a, uint32(aL))))
		aO = ch * ci
		aP = int32(uint32(aO*i>>(uint(c)%32)*f+aO) >> (uint(c) % 32))
		*(*uint16)(unsafe.Add(a, uint32(aN))) = uint16(aP)
		cj = int32(*(*int16)(unsafe.Add(a, uint32(aK))))
		ck = int32(*(*int16)(unsafe.Add(a, uint32(aG))))
		aQ = cj * ck
		cl = int32(uint32(aQ*i>>(uint(c)%32)*f+aQ)>>(uint(c)%32)) + aP
		*(*uint16)(unsafe.Add(a, uint32(aN))) = uint16(cl)
		aR = q + 8
		if aR != 512 {
			q = aR
			K = K + z
			continue
		}
		break
		break
	}
	A = -512
	for {
		B = l0 + A
		aS = 512
		aT = B + aS
		C = A + k
		cm = int32(*(*uint16)(unsafe.Add(a, uint32(C+aS))))
		cn = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
		co = cm + cn
		*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(co)
		aU = 514
		aV = B + aU
		cp = int32(*(*uint16)(unsafe.Add(a, uint32(C+aU))))
		cq = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
		cr = cp + cq
		*(*uint16)(unsafe.Add(a, uint32(aV))) = uint16(cr)
		aW = 516
		aX = B + aW
		cs = int32(*(*uint16)(unsafe.Add(a, uint32(C+aW))))
		ct = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
		cu = cs + ct
		*(*uint16)(unsafe.Add(a, uint32(aX))) = uint16(cu)
		aY = 518
		aZ = B + aY
		cv = int32(*(*uint16)(unsafe.Add(a, uint32(C+aY))))
		cw = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
		cx = cv + cw
		*(*uint16)(unsafe.Add(a, uint32(aZ))) = uint16(cx)
		a0 = A + 8
		if a0 != 0 {
			A = a0
			continue
		}
		break
		break
	}
	a1 = 1024
	u = 0
	O = 24422704
	for {
		v = k + u
		w = l2 + a1 + u
		D = 2
		a2 = w + D
		cy = int32(*(*int16)(unsafe.Add(a, uint32(a2))))
		x = l1 + a1 + u
		a3 = x + D
		cz = int32(*(*int16)(unsafe.Add(a, uint32(a3))))
		a4 = cy * cz
		j = -218038272
		d = 16
		g = -3329
		a5 = int32(*(*int16)(unsafe.Add(a, uint32(O))))
		a6 = (a4*j>>(uint(d)%32)*g + a4) >> (uint(d) % 32) * a5
		a7 = int32(uint32(a6*j>>(uint(d)%32)*g+a6) >> (uint(d) % 32))
		*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(a7)
		cA = int32(*(*int16)(unsafe.Add(a, uint32(w))))
		cB = int32(*(*int16)(unsafe.Add(a, uint32(x))))
		a8 = cA * cB
		cC = a7 + int32(uint32(a8*j>>(uint(d)%32)*g+a8)>>(uint(d)%32))
		*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(cC)
		a9 = v + D
		cD = int32(*(*int16)(unsafe.Add(a, uint32(a2))))
		cE = int32(*(*int16)(unsafe.Add(a, uint32(x))))
		ba = cD * cE
		bb = int32(uint32(ba*j>>(uint(d)%32)*g+ba) >> (uint(d) % 32))
		*(*uint16)(unsafe.Add(a, uint32(a9))) = uint16(bb)
		cF = int32(*(*int16)(unsafe.Add(a, uint32(w))))
		cG = int32(*(*int16)(unsafe.Add(a, uint32(a3))))
		bc = cF * cG
		cH = int32(uint32(bc*j>>(uint(d)%32)*g+bc)>>(uint(d)%32)) + bb
		*(*uint16)(unsafe.Add(a, uint32(a9))) = uint16(cH)
		P = 4
		bd = v + P
		Q = 6
		be = w + Q
		cI = int32(*(*int16)(unsafe.Add(a, uint32(be))))
		bf = x + Q
		cJ = int32(*(*int16)(unsafe.Add(a, uint32(bf))))
		bg = cI * cJ
		bh = a5 * ((bg*j>>(uint(d)%32)*g + bg) >> (uint(d) % 32))
		bi = int32(uint32(bh*218038272>>(uint(d)%32)*g-bh) >> (uint(d) % 32))
		*(*uint16)(unsafe.Add(a, uint32(bd))) = uint16(bi)
		bj = w + P
		cK = int32(*(*int16)(unsafe.Add(a, uint32(bj))))
		bk = x + P
		cL = int32(*(*int16)(unsafe.Add(a, uint32(bk))))
		bl = cK * cL
		cM = bi + int32(uint32(bl*j>>(uint(d)%32)*g+bl)>>(uint(d)%32))
		*(*uint16)(unsafe.Add(a, uint32(bd))) = uint16(cM)
		bm = v + Q
		cN = int32(*(*int16)(unsafe.Add(a, uint32(be))))
		cO = int32(*(*int16)(unsafe.Add(a, uint32(bk))))
		bn = cN * cO
		bo = int32(uint32(bn*j>>(uint(d)%32)*g+bn) >> (uint(d) % 32))
		*(*uint16)(unsafe.Add(a, uint32(bm))) = uint16(bo)
		cP = int32(*(*int16)(unsafe.Add(a, uint32(bj))))
		cQ = int32(*(*int16)(unsafe.Add(a, uint32(bf))))
		bp = cP * cQ
		cR = int32(uint32(bp*j>>(uint(d)%32)*g+bp)>>(uint(d)%32)) + bo
		*(*uint16)(unsafe.Add(a, uint32(bm))) = uint16(cR)
		bq = u + 8
		if bq != 512 {
			u = bq
			O = O + D
			continue
		}
		break
		break
	}
	E = -512
	for {
		F = l0 + E
		br = 512
		bs = F + br
		G = E + k
		cS = int32(*(*uint16)(unsafe.Add(a, uint32(G+br))))
		cT = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
		cU = cS + cT
		*(*uint16)(unsafe.Add(a, uint32(bs))) = uint16(cU)
		bt = 514
		bu = F + bt
		cV = int32(*(*uint16)(unsafe.Add(a, uint32(G+bt))))
		cW = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
		cX = cV + cW
		*(*uint16)(unsafe.Add(a, uint32(bu))) = uint16(cX)
		bv = 516
		bw = F + bv
		cY = int32(*(*uint16)(unsafe.Add(a, uint32(G+bv))))
		cZ = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
		c0 = cY + cZ
		*(*uint16)(unsafe.Add(a, uint32(bw))) = uint16(c0)
		bx = 518
		by = F + bx
		c1 = int32(*(*uint16)(unsafe.Add(a, uint32(G+bx))))
		c2 = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
		c3 = c1 + c2
		*(*uint16)(unsafe.Add(a, uint32(by))) = uint16(c3)
		bz = E + 8
		if bz != 0 {
			E = bz
			continue
		}
		break
		break
	}
	R = 0
	for {
		S = l0 + R
		bA = int32(*(*int16)(unsafe.Add(a, uint32(S))))
		bB = 20159
		bC = 26
		bD = -3329
		c4 = bA*bB>>(uint(bC)%32)*bD + bA
		*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(c4)
		bE = S + 2
		bF = int32(*(*int16)(unsafe.Add(a, uint32(bE))))
		c5 = bF*bB>>(uint(bC)%32)*bD + bF
		*(*uint16)(unsafe.Add(a, uint32(bE))) = uint16(c5)
		bG = R + 4
		if bG != 512 {
			R = bG
			continue
		}
		break
		break
	}
	m.G0 = k + 512
	return
}
func Fn27854(m *base.Module, l0 float64, l1 float64, l2 int32) float64 {
	var i, j, x, k, l int32
	var e, n int64
	var o, b, f, d, p, a, g, c, q, r, s, t, u, h, v, w float64
	i = 0
	e = base.I64_reinterpret_f64(l0)
	j = base.B2i32(uint64(e&9223372002495037440) < 4604249089280835585)
	if j == i {
		x = base.B2i32(0 <= e)
		if 0 <= e {
			o = l1
		} else {
			o = base.F64_neg(l1)
		}
		b = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(l0)), base.F64_sub(float64(3.061616997868383e-17), o))
		f = float64(0)
		k = x
	} else {
		b = l0
		f = l1
		k = i
	}
	d = base.F64_mul(b, b)
	p = base.F64_mul(b, d)
	a = base.F64_mul(d, d)
	g = base.F64_add(base.F64_mul(p, float64(0.3333333333333341)), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(d, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), f)), f))
	c = base.F64_add(b, g)
	if j == 0 {
		l = 1
		q = base.F64_convert_i32_s(l - l2<<(uint(l)%32))
		r = base.F64_add(b, base.F64_sub(g, base.F64_div(base.F64_mul(c, c), base.F64_add(c, q))))
		s = base.F64_sub(q, base.F64_add(r, r))
		if k != 0 {
			t = s
		} else {
			t = base.F64_neg(s)
		}
		return t
	}
	if l2 != 0 {
		u = base.F64_div(float64(-1), c)
		n = -4294967296
		h = base.F64_reinterpret_i64(base.I64_reinterpret_f64(u) & n)
		v = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & n)
		w = base.F64_add(base.F64_mul(u, base.F64_add(base.F64_mul(h, base.F64_sub(g, base.F64_sub(v, b))), base.F64_add(base.F64_mul(h, v), float64(1)))), h)
	} else {
		w = c
	}
	return w
}
func Fn27932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H, c, j, u, k, l, f, v, w, I, n, J, K, L, N, o int32
	var O, P, p, x, y, q, d, z, g, A, B, b, C, h, Q, D int32
	var e, r, E, s, t, i, F, R, G int32
	_ = P
	H = m.G0
	c = H - 496
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	if l3 <= 1 {
		goto a
	}
	j = l3
	u = l0
	k = c | 4
	l = 1
c:
	f = u + (0 - l1)
	v = 2
	w = j - v
	I = *(*int32)(unsafe.Add(a, uint32(l4+w<<(uint(v)%32))))
	n = f - I
	J = Fn13413(m, l0, n, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if 0 <= J {
		goto d
	}
e:
	o = Fn13413(m, n, f, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = base.B2i32(0 <= o)
	if 0 <= o {
		goto f
	}
	p = f
g:
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	x = 1
	y = l + x
	if 0 <= o {
		goto h
	}
	q = w
i:
	if 1 < q {
		j = q
		u = p
		k = k + 4
		l = y
		goto c
	}
	d = y
j:
	if uint32(d) < 2 {
		goto a
	}
	z = c + d<<2
	*(*int32)(unsafe.Add(a, uint32(z))) = c + 240
	if l1 == 0 {
		goto a
	}
	g = l1
k:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = 256
	if uint32(B) <= uint32(g) {
		goto l
	}
	b = g
m:
	C = 0
	h = base.B2i32(b == C)
	if h == C {
		goto n
	}
o:
	D = d & -2
	e = c
	r = A
p:
	E = e + 4
	s = *(*int32)(unsafe.Add(a, uint32(E)))
	if h == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(e))) = b + r
	t = e + 8
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	if h == 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(E))) = b + s
	F = D - 2
	if F != 0 {
		D = F
		e = t
		r = i
		goto p
	}
	if d&1 != 0 {
		goto u
	}
v:
	G = g - b
	if G != 0 {
		g = G
		goto k
	}
a:
	m.G0 = c + 496
	return
b:
	return
d:
	L = Fn13413(m, l0, f, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if 0 <= L {
		d = l
		goto j
	}
	goto e
f:
	p = n
	goto g
h:
	q = j - x
	goto i
l:
	b = B
	goto m
n:
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	base.MemoryCopy(m, Q, A, b)
	goto o
q:
	base.MemoryCopy(m, r, s, b)
	goto r
s:
	base.MemoryCopy(m, s, i, b)
	goto t
u:
	if h == 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(t))) = b + i
	goto v
w:
	R = *(*int32)(unsafe.Add(a, uint32(e+12)))
	base.MemoryCopy(m, i, R, b)
	goto x
}
