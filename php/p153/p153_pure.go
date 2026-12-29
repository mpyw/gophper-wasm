//go:build !arm64 && !amd64

package p153

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p152"
	"math"
	"unsafe"
)

func Fn203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = 9749860
f:
	h = Fn291(m, b+36, b+44, e, b+40, g)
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
	A = Fn11852(m, l2, i, 9234459, b+32)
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
	Fn9443(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 0
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	o = Fn11852(m, l2, 0, 9234488, b)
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
	Fn9443(m, E)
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
	Fn9443(m, L)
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
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = 0
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	w = Fn11852(m, l2, 0, 9234459, b+16)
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
	J = Fn9499(m, I)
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
func Fn352(m *base.Module, l0 int32, l1 int32) int64 {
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
	q = Fn9498(m, 1, p)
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
	F = Fn28005(m, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn9443(m, q)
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
func Fn423(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn9547(m, e, k)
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
	Fn9530(m, s, v, 0, t, u)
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
	X = Fn9574(m, l1, W)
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
	Fn9658(m, ab, ac, 8894451, 2, d+588, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
d:
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	U = Fn9987(m, T, 8998283, 0)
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
	g = Fn14356(m, c+16, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	P = Fn13675(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn14297(m, g)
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
	Fn9538(m, 2, 9078391, 0)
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
	Fn9529(m, j, 2)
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
	E = Fn9553(m, f, b+8, o)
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
	K = Fn13460(m, 0, b+4, J)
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
func Fn625(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, a, c, n, o, p, q, r, s, t, g, u, h, v, i, j int32
	var w, k, x, e, y, z, d, l, A int32
	f = 0
	a = l0
a:
	c = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	switch c - 112 {
	case 0:
		goto e
	case 1, 2, 3, 4, 5, 6:
		goto f
	case 7:
		goto g
	default:
	}
	if c == 0 {
		g = f
		goto c
	}
f:
	if uint32((c-125)&255) <= 1 {
		goto h
	}
	switch c - 85 {
	case 0, 1, 2, 3, 4, 5, 9, 10, 11:
		goto i
	case 6, 7, 8, 12:
		goto j
	default:
	case 52, 53, 57, 58:
		goto k
	case 69, 71, 73, 75, 77:
		goto l
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[3]))))
	d = a + z
	if l1 == 0 {
		a = d
		goto a
	}
	if 55 < uint32((c-29)&255) {
		a = d
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d-1))))
	if uint32(l) < 192 {
		a = d
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l&63)+uint32(_consts[4]))))
	a = d + A
	goto a
b:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[3]))))
	a = y + (a + e)
	goto a
l:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	e = x
	goto b
j:
	j = 2
	w = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	if uint32((w-15)&255) < uint32(j) {
		goto m
	}
	k = 0
n:
	e = k
	goto b
i:
	h = 2
	v = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if uint32((v-15)&255) < uint32(h) {
		goto o
	}
	i = 0
p:
	e = i
	goto b
q:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[3]))))
	a = a + u
	goto a
c:
	return g
g:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(a)+6)))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a)+5)))
	a = p + (a + q<<8)
	goto a
e:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	a = n + (a + o<<8)
	goto a
d:
	g = a
	goto c
h:
	if l2 < f {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[3]))))
	a = a + r
	goto a
k:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(a)+4)))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	if s|t<<8 != l2 {
		goto q
	}
	goto d
o:
	i = h
	goto p
m:
	k = j
	goto n
}
func Fn721(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, i, q, r, j, s, k, t, f, u, v, w, x, y int32
	var l, z, A, B, C, D, E, F, G, H, c, I, d, e, J, K int32
	var L, g, n, h, N, O, P, Q int32
	var R int64
	o = m.G0
	b = o - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 8676233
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
	q = Fn9565(m, p, 8704561, b+16)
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
	z = Fn20111(m, u, v, w, x, R, int32(uint32(l)>>1), b+60)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto e
	}
	c = Fn9463(m)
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
	n = 8992232
g:
	h = Fn9233(m, 9893188, c, 0, n)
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
	Fn11878(m, k, 8916504, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
e:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = Fn20170(m, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = Fn19995(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	Fn697(m, j, C, 8577646, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	n = 8994880
	goto g
}
func Fn903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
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
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	af = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = 0
	ag = Fn881(m, l2, ae, af, A)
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
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	an = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = an + d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = o
	ao = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ao + d
	B = 1
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn895(m, b+28)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn895(m, b+24)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn895(m, b+20)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn895(m, l3)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn895(m, b+16)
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
	Fn895(m, l3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn893(m, 1, l4)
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
	au = *(*int32)(unsafe.Add(a, _consts[7]))
	av = Fn887(m, at, au, b+24, b+16, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = 1
	ax = *(*int32)(unsafe.Add(a, _consts[5]))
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
	O = Fn904(m, N, N, l4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn895(m, b+28)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	aJ = Fn888(m, O, l2, b+28, l4)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	P = 1
	aL = *(*int32)(unsafe.Add(a, _consts[5]))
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
	L = Fn904(m, aB, aC, l4)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn895(m, b+12)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	aF = Fn888(m, L, l2, b+12, l4)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn957(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c7, b, c8, c9, da, d, db, U, aC, aD, aE, aF, aG, aH, V, dc int32
	var aI, aJ, aK, aL, aM, aN, dd, aO, aP, aQ, W, aR, aS, aT, X, de int32
	var aU, aV, aW, aX, aY, aZ, df, a0, a1, a2, Y, a3, a4, a5, Z, dg int32
	var a6, a7, a8, a9, ba, bb, dh, bc, bd, be, aa, e, bf, h, bg, di int32
	var f, bh, J, bi, ab, bj, bk, bl, bm, bn, bo, ac, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, ad, p, K, by, bz, bA, bB, ae, af, dj, bC int32
	var bD, bE, v, j, k, ag, bF, dk, ah, ai, aj, ak, l, w, bG, n int32
	var i, o, bH, bI, bJ, bK, q, x, bL, c, bM, dl, bN, bO, dm, bP int32
	var bQ, bR, y, r, al, bS, L, bT, bU, bV, bW, z, s, bX, bY, bZ int32
	var b0, b1, b2, b3, am, b4, dn, do, b5, b6, dp, b7, dq, b8, A, N int32
	var B, b9, ca, dr, cb, cc, cd, ce, cf, cg, C, O, ch, ci, cj, ck int32
	var cl, cm, cn, co, cp, an, P, cq, ao, cr, ap, aq, cs, ct, ds, cu int32
	var cv, cw, ar, as, Q, at, au, av, R, D, t, aw, cx, cy, cz, cA int32
	var E, u, cB, ax, S, F, T, cC, cD, cE, g, cF, dt, du, cG, ay int32
	var cH, cI, cJ, cK, cL, cM, dv, cN, dw, cO, cP, cQ, az, cR, cS, cT int32
	var cU, cV, cW, aA, dx, cX, cY, cZ, c0, c1, c2, dy, c3, c4, c5, G int32
	var dz, dA, aB, H, I, dB, c6, dC int32
	_ = dl
	c7 = m.G0
	b = c7 - 32
	m.G0 = b
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	c9 = Fn9565(m, c8, 8713330, b)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto h
	}
	if c9 != -1 {
		goto p
	}
q:
	m.G0 = b + 32
	return
h:
	return
p:
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	db = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch db - 1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	default:
	}
	az = 0
	if 3758128430 <= uint32(d-536838867) {
		goto w
	}
	c3 = az
	c4 = az
	c5 = az
x:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = c3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = c4
	*(*int32)(unsafe.Add(a, uint32(b+16))) = c5
y:
	G = 9903216
c:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(G+dz<<2)))
	aB = dA
z:
	H = Fn28022(m, aB)
	a = m.M
	I = Fn9490(m, H&-8+24)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(I))) = 94489280513
	c6 = I + 16
	if H != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	dC = 0
	*(*uint8)(unsafe.Add(a, uint32(H+c6))) = uint8(dC)
	goto q
v:
	ay = 0
	if 4294962183 <= uint32(d-2380953) {
		goto C
	}
	cO = ay
	cP = ay
	cQ = ay
D:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = cP
	*(*int32)(unsafe.Add(a, uint32(b+20))) = cQ
	*(*int32)(unsafe.Add(a, uint32(b+16))) = cO
	G = 9903152
	goto c
u:
	aa = b + 12
	e = b + 20
	bf = 16
	h = b + bf
	bg = 0
	di = m.G0
	f = di - bf
	m.G0 = f
	if uint32(d-324542847) <= 3970772446 {
		goto E
	}
	J = base.I32_div_u_s(d-347687, int32(6940))
	bi = J*45971 + 31524
	ab = 16
	bj = int32(uint32(bi)>>(uint(ab)%32)) + J*2744
	bk = 25920
	bl = base.I32_div_u_s(bj, bk)
	bm = (bl*39616+bj)<<(uint(ab)%32) | bi&65535
	bn = base.I32_div_u_s(bm, bk)
	bo = bn*-25920 + bm
	ac = bn | bl<<(uint(ab)%32)
	bp = d - 354627
	if ac < bp {
		goto F
	}
	p = ac
	K = bo
	by = J
G:
	bz = d - 348071
	if p <= bz {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	dk = base.I32_rem_u_s(p, int32(7))
	ah = p
	ai = K
	aj = dk
	ak = bg
i:
	l = ah
	w = ai
	bG = 1
	n = aj
	i = ak
I:
	o = d - 347997
	if w <= 19439 {
		goto J
	}
	bI = 1
	bJ = l + bI
	bK = n + bI
	if bK == 7 {
		bL = bJ
		goto K
	}
	q = bJ
	x = bK
d:
	if 5 < uint32(x) {
		c = q
		goto j
	}
	if int32(1)<<(uint(x)%32)&41 == 0 {
		c = q
		goto j
	}
	bL = q
K:
	c = bL + 1
j:
	bM = by * 19
	if c <= o {
		goto L
	}
	bY = bM + i
	*(*int32)(unsafe.Add(a, uint32(aa))) = bY
	if uint32(c) <= uint32(d-347820) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	am = o - c
	*(*int32)(unsafe.Add(a, uint32(h))) = am + 207
	b4 = 1
	dn = base.I32_rem_s(bY-b4, int32(19))
	if b4<<(uint(dn)%32)&337060 != 0 {
		goto N
	}
	if -207 < am {
		goto b
	}
	b6 = -2
O:
	dp = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dp + b6
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b7 + 30
	if -30 < b7 {
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dq - 1
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b8 + 29
	if -29 < b8 {
		goto b
	}
	A = 0
	N = l - 365
	B = base.I32_div_s(N+310, int32(6940))
	if 324194849 < N {
		C = A
		O = A
		goto k
	}
	b9 = B*45971 + 31524
	ca = int32(uint32(b9) >> 16)
	dr = base.I32_div_u_s(ca^2147483640, int32(2744))
	if uint32(dr) < uint32(B) {
		C = A
		O = A
		goto k
	}
	cb = ca + B*2744
	cc = 25920
	cd = base.I32_div_u_s(cb, cc)
	ce = 16
	cf = b9&65535 | (cd*39616+cb)<<(uint(ce)%32)
	cg = base.I32_div_u_s(cf, cc)
	C = cg | cd<<(uint(ce)%32)
	O = cg*-25920 + cf
k:
	ch = N - 6630
	if C < ch {
		goto P
	}
	P = C
	cq = B
	ao = O
Q:
	cr = N - 74
	if cr < P {
		at = A
		au = P
		av = ao
		goto l
	}
	ap = 0
	aq = 9903344
	cs = P
	ct = ao
R:
	ds = *(*int32)(unsafe.Add(a, uint32(aq)))
	cu = ds*765433 + ct
	cv = 25920
	cw = base.I32_div_s(cu, cv)
	ar = cu - cw*cv
	as = ap + 1
	Q = cs + cw
	if 16 < uint32(ap) {
		at = as
		au = Q
		av = ar
		goto l
	}
	if Q <= cr {
		ap = as
		aq = aq + 4
		cs = Q
		ct = ar
		goto R
	}
	at = as
	au = Q
	av = ar
l:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = cq
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	*(*int32)(unsafe.Add(a, uint32(f+12))) = au
	*(*int32)(unsafe.Add(a, uint32(f+8))) = av
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	t = base.I32_rem_s(D, int32(7))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aw <= 19439 {
		goto S
	}
	cy = 1
	cz = D + cy
	cA = t + cy
	if cA == 7 {
		cB = cz
		goto T
	}
	E = cA
	u = cz
e:
	if 5 < uint32(E) {
		ax = u
		goto m
	}
	if int32(1)<<(uint(E)%32)&41 == 0 {
		ax = u
		goto m
	}
	cB = u
T:
	ax = cB + 1
m:
	S = c
	F = ax
f:
	T = o - F
	cC = T - 29
	cD = S - F
	if base.B2i32(cD != 385)&base.B2i32(cD != 355) == 0 {
		goto U
	}
	if T <= 58 {
		goto V
	}
	cE = -58
W:
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	g = cE + T
a:
	*(*int32)(unsafe.Add(a, uint32(h))) = g
b:
	m.G0 = f + 16
	cF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cF <= 0 {
		aB = 9357320
		goto z
	}
	dt = base.I32_rem_u_s(cF-1, int32(19))
	du = *(*int32)(unsafe.Add(a, uint32(dt<<2)+uint32(_consts[8])))
	if du == 13 {
		goto X
	}
	cG = 9903488
Y:
	G = cG
	goto c
t:
	Y = 0
	if 3758128467 <= uint32(d-536838830) {
		goto Z
	}
	bc = Y
	bd = Y
	be = Y
aa:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = bc
	*(*int32)(unsafe.Add(a, uint32(b+20))) = be
	*(*int32)(unsafe.Add(a, uint32(b+16))) = bd
	G = 9903280
	goto c
s:
	W = 0
	if 3758128467 <= uint32(d-536838830) {
		goto ab
	}
	a0 = W
	a1 = W
	a2 = W
ac:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = a0
	*(*int32)(unsafe.Add(a, uint32(b+20))) = a2
	*(*int32)(unsafe.Add(a, uint32(b+16))) = a1
	goto y
r:
	U = 0
	if 3758128430 <= uint32(d-536838867) {
		goto ad
	}
	aO = U
	aP = U
	aQ = U
ae:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aO
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aP
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aQ
	G = 9903280
	goto c
ad:
	aC = d<<2 + 128179
	aD = 146097
	aE = base.I32_div_u_s(aC, aD)
	aF = aC - aE*aD | 3
	aG = 1461
	aH = base.I32_div_u_s(aF, aG)
	V = aF - aH*aG
	dc = base.B2i32(1223 < uint32(V))
	aI = aH + aE*100 + dc
	if uint32(aI) < 4801 {
		goto af
	}
	aJ = -4800
ag:
	aK = 2
	aL = int32(uint32(V)>>(uint(aK)%32))*5 + aK
	aM = base.I32_div_u_s(aL&65535, int32(153))
	if 1223 < uint32(V) {
		goto ah
	}
	aN = 3
ai:
	dd = base.I32_div_u_s((aL-aM*153)&255, int32(5))
	aO = aJ + aI
	aP = aM + aN
	aQ = dd + 1
	goto ae
af:
	aJ = -4801
	goto ag
ah:
	aN = -9
	goto ai
ab:
	aR = d<<2 + 128331
	aS = 1461
	aT = base.I32_div_u_s(aR, aS)
	X = aR - aT*aS
	de = base.B2i32(1223 < uint32(X))
	aU = aT + de
	if uint32(aU) < 4801 {
		goto aj
	}
	aV = -4800
ak:
	aW = 2
	aX = int32(uint32(X)>>(uint(aW)%32))*5 + aW
	aY = base.I32_div_u_s(aX&65535, int32(153))
	if 1223 < uint32(X) {
		goto al
	}
	aZ = 3
am:
	df = base.I32_div_u_s((aX-aY*153)&255, int32(5))
	a0 = aV + aU
	a1 = df + 1
	a2 = aY + aZ
	goto ac
aj:
	aV = -4801
	goto ak
al:
	aZ = -9
	goto am
Z:
	a3 = d<<2 + 128331
	a4 = 1461
	a5 = base.I32_div_u_s(a3, a4)
	Z = a3 - a5*a4
	dg = base.B2i32(1223 < uint32(Z))
	a6 = a5 + dg
	if uint32(a6) < 4801 {
		goto an
	}
	a7 = -4800
ao:
	a8 = 2
	a9 = int32(uint32(Z)>>(uint(a8)%32))*5 + a8
	ba = base.I32_div_u_s(a9&65535, int32(153))
	if 1223 < uint32(Z) {
		goto ap
	}
	bb = 3
aq:
	dh = base.I32_div_u_s((a9-ba*153)&255, int32(5))
	bc = a7 + a6
	bd = dh + 1
	be = ba + bb
	goto aa
an:
	a7 = -4801
	goto ao
ap:
	bb = -9
	goto aq
E:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(aa))) = bh
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	g = bg
	goto a
F:
	bq = ac
	br = bo
	bs = J
ar:
	bt = br + 179876755
	bu = 25920
	bv = base.I32_div_s(bt, bu)
	bw = bt - bv*bu
	bx = bs + 1
	ad = bq + bv
	if ad < bp {
		bq = ad
		br = bw
		bs = bx
		goto ar
	}
	p = ad
	K = bw
	by = bx
	goto G
H:
	bA = p
	bB = K
	ae = 0
	af = 9903344
as:
	dj = *(*int32)(unsafe.Add(a, uint32(af)))
	bC = dj*765433 + bB
	bD = 25920
	bE = base.I32_div_s(bC, bD)
	v = bC - bE*bD
	j = ae + 1
	k = bA + bE
	if 16 < uint32(ae) {
		goto at
	}
	if k <= bz {
		bA = k
		bB = v
		ae = j
		af = af + 4
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	ag = base.I32_rem_s(k, int32(7))
	if 18 < uint32(j) {
		ah = k
		ai = v
		aj = ag
		ak = j
		goto i
	}
	bF = 0
	if int32(1)<<(uint(j)%32)&337060 == bF {
		ah = k
		ai = v
		aj = ag
		ak = j
		goto i
	}
	l = k
	w = v
	bG = bF
	n = ag
	i = j
	goto I
J:
	if base.B2i32(n == 2)&bG&base.B2i32(9924 <= w) != 0 {
		goto au
	}
	if w < 16789 {
		goto av
	}
	if int32(base.Ui32(int32(149833))>>(uint(i)%32))&base.B2i32(uint32(i) < 18)&base.B2i32(n == 1) == 0 {
		q = l
		x = n
		goto d
	}
au:
	bH = 1
	q = l + bH
	x = n + bH
	goto d
av:
	q = l
	x = n
	goto d
L:
	*(*int32)(unsafe.Add(a, uint32(aa))) = bM + i + 1
	if o < c+59 {
		goto aw
	}
	dm = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[8])))
	bP = dm*765433 + w
	bQ = 25920
	bR = base.I32_div_s(bP, bQ)
	y = bR + l
	r = base.I32_rem_s(y, int32(7))
	al = bP - bR*bQ
	if al <= 19439 {
		goto ax
	}
	bU = 1
	bV = y + bU
	bW = r + bU
	if bW == 7 {
		bX = bV
		goto ay
	}
	z = bW
	s = bV
g:
	if 5 < uint32(z) {
		S = s
		F = c
		goto f
	}
	if int32(1)<<(uint(z)%32)&41 == 0 {
		S = s
		F = c
		goto f
	}
	bX = s
ay:
	S = bX + 1
	F = c
	goto f
aw:
	dl = base.B2i32(o < c+30)
	if o < c+30 {
		goto az
	}
	bN = 2
aA:
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	if o < c+30 {
		goto aB
	}
	bO = -348026
aC:
	g = d + bO - c
	goto a
az:
	bN = 1
	goto aA
aB:
	bO = -347996
	goto aC
ax:
	if uint32(i) < 18 {
		goto aD
	}
	bS = -18
aE:
	L = bS + i
	if al < 9924 {
		goto n
	}
	if r != 2 {
		goto n
	}
	if (int32(base.Ui32(int32(187227))>>(uint(L)%32))|base.B2i32(18 < uint32(L)))&1 != 0 {
		goto aF
	}
n:
	if al < 16789 {
		z = r
		s = y
		goto g
	}
	if int32(base.Ui32(int32(149833))>>(uint(L)%32))&base.B2i32(uint32(L) < 18)&base.B2i32(r == 1) == 0 {
		z = r
		s = y
		goto g
	}
aF:
	bT = 1
	z = r + bT
	s = y + bT
	goto g
aD:
	bS = 1
	goto aE
M:
	bZ = d - 347967
	if uint32(c) < uint32(bZ) {
		goto aG
	}
	b0 = d - 347937
	if uint32(c) < uint32(b0) {
		goto aH
	}
	b1 = d - 347908
	if uint32(c) < uint32(b1) {
		goto aI
	}
	b2 = d - 347878
	if uint32(c) < uint32(b2) {
		goto aJ
	}
	b3 = d - 347849
	if uint32(c) < uint32(b3) {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 8
	g = d - c - 347819
	goto a
aG:
	*(*int32)(unsafe.Add(a, uint32(e))) = 13
	g = bZ - c
	goto a
aH:
	*(*int32)(unsafe.Add(a, uint32(e))) = 12
	g = b0 - c
	goto a
aI:
	*(*int32)(unsafe.Add(a, uint32(e))) = 11
	g = b1 - c
	goto a
aJ:
	*(*int32)(unsafe.Add(a, uint32(e))) = 10
	g = b2 - c
	goto a
aK:
	*(*int32)(unsafe.Add(a, uint32(e))) = 9
	g = b3 - c
	goto a
N:
	if -207 < am {
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = do - 1
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b5 + 30
	if b5 <= -30 {
		b6 = -1
		goto O
	}
	goto b
P:
	ci = C
	cj = B
	ck = O
aL:
	cl = ck + 179876755
	cm = 25920
	cn = base.I32_div_s(cl, cm)
	co = cl - cn*cm
	cp = cj + 1
	an = cn + ci
	if an < ch {
		ci = an
		cj = cp
		ck = co
		goto aL
	}
	P = an
	cq = cp
	ao = co
	goto Q
S:
	if aw < 9924 {
		goto o
	}
	if t != 2 {
		goto o
	}
	if (int32(base.Ui32(int32(187227))>>(uint(R)%32))|base.B2i32(18 < uint32(R)))&1 != 0 {
		goto aM
	}
o:
	if aw < 16789 {
		E = t
		u = D
		goto e
	}
	if int32(base.Ui32(int32(149833))>>(uint(R)%32))&base.B2i32(uint32(R) < 18)&base.B2i32(t == 1) == 0 {
		E = t
		u = D
		goto e
	}
aM:
	cx = 1
	E = t + cx
	u = D + cx
	goto e
V:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	g = cC
	goto a
U:
	if 59 < T {
		cE = -59
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	g = cC
	goto a
X:
	cG = 9903424
	goto Y
C:
	cH = 2
	cI = d<<(uint(cH)%32) + 823
	cJ = 65535
	cK = 1461
	cL = base.I32_div_u_s(cI&cJ, cK)
	cM = (cI - cL*cK) & cJ
	dv = base.I32_div_u_s(cM, int32(120))
	cN = 1
	dw = base.I32_rem_u_s(int32(uint32(cM)>>(uint(cH)%32)), int32(30))
	cO = dw + cN
	cP = cL
	cQ = dv + cN
	goto D
w:
	cR = d<<2 + 128179
	cS = 146097
	cT = base.I32_div_u_s(cR, cS)
	cU = cR - cT*cS | 3
	cV = 1461
	cW = base.I32_div_u_s(cU, cV)
	aA = cU - cW*cV
	dx = base.B2i32(1223 < uint32(aA))
	cX = cW + cT*100 + dx
	if uint32(cX) < 4801 {
		goto aN
	}
	cY = -4800
aO:
	cZ = 2
	c0 = int32(uint32(aA)>>(uint(cZ)%32))*5 + cZ
	c1 = base.I32_div_u_s(c0&65535, int32(153))
	if 1223 < uint32(aA) {
		goto aP
	}
	c2 = 3
aQ:
	dy = base.I32_div_u_s((c0-c1*153)&255, int32(5))
	c3 = cY + cX
	c4 = c1 + c2
	c5 = dy + 1
	goto x
aN:
	cY = -4801
	goto aO
aP:
	c2 = -9
	goto aQ
A:
	base.MemoryCopy(m, c6, aB, H)
	goto B
}
func Fn1022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	c = Fn28022(m, l1)
	a = m.M
	d = Fn9490(m, c&-8+24)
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
	e = Fn28022(m, l2)
	a = m.M
	f = Fn9490(m, e&-8+24)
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
	Fn1041(m, l0, l0+140, b, 5, b+16)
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
	Fn986(m, l0, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if z == 4 {
		goto h
	}
	Fn11805(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn11880(m, 9022190, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = h
b:
	Fn11805(m, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn11805(m, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn11805(m, b+48)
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
	Fn11882(m, 9022190, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 1
	goto b
}
func Fn1528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, x, i, j, y, z, U, f, A, B, d, o, k, V, p, q int32
	var g, C, r, D, s, E, t, F, G, H, u, W, I, v, J, K int32
	var l, X, e, Y, n, Z, aa, ab, ac, L, N, ad, ae, O, P, af int32
	var ag, ah, ai, h, aj, Q, ak, al, am, an, ao, c int32
	var b, R, w, S float64
	T = m.G0
	x = 16
	i = T - x
	m.G0 = i
	j = l0 - x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if y == 10 {
		goto g
	}
	f = l1
	A = y
h:
	switch A&255 - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	Fn11879(m, an, f, 3)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = 0
b:
	m.G0 = i + 16
	return c
j:
	b = *(*float64)(unsafe.Add(a, uint32(f)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(b)<<1) {
		goto l
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto m
	}
	h = base.I32_trunc_sat_f64_s(b)
f:
	if base.F64_lt(b, float64(-2.147483648e+09)) != 0 {
		goto d
	}
	if base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto d
	}
	if base.F64_eq(b, base.F64_convert_i32_s(h)) != 0 {
		goto d
	}
	Fn11652(m, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	Q = 0
	if h < Q {
		c = Q
		goto b
	}
	ak = Fn1341(m, j)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = base.B2i32(h < ak)
	goto b
i:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if P < O {
		c = O
		goto b
	}
	af = Fn1341(m, j)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = base.B2i32(P < af)
	goto b
k:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < o {
		n = d
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if o <= 47 {
		goto n
	}
o:
	p = d + 16
	q = i + 12
	g = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	r = base.B2i32(C == 45)
	D = p + r
	s = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	if base.B2i32(s == 48)&base.B2i32(2 <= uint32(k)) != 0 {
		e = g
		goto c
	}
	E = k - r
	if 10 < E {
		e = g
		goto c
	}
	if base.B2i32(E == 10)&base.B2i32(51 <= s) != 0 {
		e = g
		goto c
	}
	t = s - 48
	*(*int32)(unsafe.Add(a, uint32(q))) = t
	if C == 45 {
		goto p
	}
	F = 1
q:
	if k != F {
		goto r
	}
	l = t
s:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if X == 45 {
		goto t
	}
	if l < 0 {
		e = g
		goto c
	}
u:
	e = 1
c:
	if e != 0 {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	n = Y
e:
	Z = *(*int32)(unsafe.Add(a, uint32(B)+36))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, B, n, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	c = ab
	goto b
g:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	f = z + 8
	A = U
	goto h
v:
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if N < L {
		c = L
		goto b
	}
	ad = Fn1341(m, j)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = base.B2i32(N < ad)
	goto b
n:
	if o != 45 {
		n = d
		goto e
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((V-58)&255) < 246 {
		n = d
		goto e
	}
	goto o
p:
	F = 2
	goto q
r:
	G = r ^ -1 + k
	H = t
	u = D + 1
w:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	I = (W - 48) & 255
	if 9 < uint32(I) {
		e = g
		goto c
	}
	v = H*10 + I
	*(*int32)(unsafe.Add(a, uint32(q))) = v
	J = 1
	K = G - J
	if K != 0 {
		G = K
		H = v
		u = u + J
		goto w
	}
	l = v
	goto s
t:
	if l-1 < 0 {
		e = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0 - l
	goto u
a:
	return 0
l:
	Fn11653(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = 0
	goto f
m:
	Fn11653(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	R = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), R)), b)
	if base.F64_lt(w, float64(0)) != 0 {
		goto x
	}
	S = w
y:
	h = base.I32_trunc_sat_f64_u(S)
	goto f
x:
	S = base.F64_add(base.F64_ceil(w), R)
	goto y
}
func Fn1678(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, c, f, o, h, p, j, v, w, x, y, z, q, A, B int32
	var C, b, k, r, D, E, F, G, H, l, I, J, g, K, L, N int32
	var O, s, P, i, Q, n, R, S, d, T, U, e, V int32
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	h = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if h == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1127
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = o
	e = h
a:
	V = m.G0
	m.G0 = V + 32
	return e
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if j == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn2968(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1127
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = U
	e = d
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1127
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = *(*int32)(unsafe.Add(a, uint32(p)+48))
	x = *(*int32)(unsafe.Add(a, uint32(w)+24))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, v, x, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if B&4 != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if C != 0 {
		goto c
	}
	if q != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r = *(*int32)(unsafe.Add(a, uint32(k)+12))
	D = *(*int32)(unsafe.Add(a, uint32(r)+48))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if E == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1127
	l = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if l != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = Fn2968(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = g
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = L
	N = *(*int32)(unsafe.Add(a, uint32(r)+48))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	s = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	P = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	i = g
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	e = i
	goto a
b:
	return 0
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if n == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	e = R
	goto a
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if F != 0 {
		G = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(l0))) = G
		H = *(*int32)(unsafe.Add(a, uint32(b)))
		e = H
		goto a
	}
	e = 0
	goto a
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = I
	i = l
	goto i
j:
	e = 0
	goto a
}
func Fn1813(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, u, b, h, p, v, i, w, x, q, y, z, e, r, A, s int32
	var B, C, j, k, l, n, D, E, d, f, F, g, o, G, H, I int32
	var J, t, K, L, N int32
	c = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 516
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-4) <= 4294967292 {
		goto g
	}
	if h == 1 {
		d = c
		goto b
	}
	i = l0 - -64
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if w == 4 {
		goto h
	}
	q = 2
	y = Fn9553(m, i, b+12, q)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto d
	}
	j = 9
	k = i
	l = q
	n = 0
e:
	Fn9530(m, j, l, 0, n, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	m.G0 = b + 16
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(f-512) < 12 {
		goto c
	}
	if f == 1024 {
		goto c
	}
	if uint32(f-256) < 22 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn8929(m, 0, 2, 8960233, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
i:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	d = E
	goto b
g:
	p = 1
	Fn9529(m, p, 3)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		j = p
		k = c
		l = c
		n = 0
		goto e
	}
a:
	return
d:
	if h != 3 {
		d = c
		goto b
	}
	e = l0 + 80
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if r == 7 {
		goto i
	}
	if r == 4 {
		goto j
	}
	s = 3
	B = Fn9553(m, e, b+8, s)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		d = c
		goto b
	}
	j = 9
	k = e
	l = s
	n = 8
	goto e
h:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	goto d
j:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	d = c
	goto b
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o&255 == 7 {
		goto k
	}
	if o&65280 != 0 {
		goto l
	}
m:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	t = o
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn1811(m, l1, K, d, L, 3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto f
k:
	G = Fn11286(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	t = 775
	goto n
l:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
	goto m
}
func Fn1828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))))
	g = 2
	h = 1
	*(*int32)(unsafe.Add(a, uint32(b+B<<(uint(g)%32)))) = h
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))))
	*(*int32)(unsafe.Add(a, uint32(b+C<<(uint(g)%32)))) = h
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	*(*int32)(unsafe.Add(a, uint32(b+D<<(uint(g)%32)))) = h
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))))
	*(*int32)(unsafe.Add(a, uint32(b+E<<(uint(g)%32)))) = h
	u = c + 4
	if u != 0 {
		c = u
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(p)+12))
	d = Fn9490(m, F&-8+24)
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
	Fn11805(m, l0)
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
func Fn1860(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[13]))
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
	Fn9530(m, 3, 1, P+16, 0, e)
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
	Fn9529(m, p, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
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
	U = Fn9553(m, n, b+12, 3)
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
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14]))) = 1
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15]))) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ab = Fn2096(m, o, l, aa, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto o
	}
	D = 0
	Fn8929(m, D, 2, 8787250, D)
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
	N = *(*int32)(unsafe.Add(a, _consts[13]))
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
	Fn9530(m, 9, 1, 0, 18, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
j:
	x = l0 - -64
	y = Fn9550(m, x, 2)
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
	Fn9530(m, 9, z, 0, z, x)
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
	Fn9530(m, 9, 3, B, B, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9538(m, 3, 8959405, b)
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
func Fn2511(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, d, b, z, A, B, C, h, D, E, F, i, j, G, H, k int32
	var I, l, J, n, K, L, N, g, o, p, O, q, r, P, Q, R int32
	var s, c, t, S, u, T, v, w, x, U, V, y, f, W, X, Y int32
	var Z, aa int32
	e = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	Fn2376(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	C = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + -8
	if B == 8 {
		goto d
	}
	h = 0
e:
	D = Fn9566(m, A, h, 9287918, d+-48)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == -1 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	i = *(*int32)(unsafe.Add(a, uint32(F)))
	j = i - 32
	Fn2376(m, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(i-24)))
	if H == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if l == 0 {
		goto g
	}
	n = Fn11639(m, l, d+-21)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	if L == 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(u) < uint32(n) {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T != 0 {
		goto j
	}
	v = 0
k:
	w = u
	x = v
l:
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2512(m, j, U, w, x, 0, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	W = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if W != 0 {
		goto m
	}
	Fn11806(m, f+8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 4
	aa = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aa
c:
	m.G0 = b - -64
	return
b:
	return
d:
	h = l0 + 16
	goto e
f:
	k = 0
	Fn11878(m, k, 8598238, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto c
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	w = J
	x = 0
	goto l
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if o == 10 {
		goto n
	}
	q = g
	r = o
o:
	switch r&255 - 2 {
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
		s = 8710982
	}
E:
	c = s
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if N == 8 {
		goto F
	}
	t = 3
G:
	Fn9537(m, t, 8679510, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto c
C:
	s = 8705109
	goto E
q:
	c = 8780740
	goto a
p:
	c = 8800673
	goto a
x:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	c = 8493992
	goto a
B:
	c = 8896023
	goto a
A:
	c = 8891287
	goto a
u:
	c = 8414685
	goto a
z:
	c = 8839066
	goto a
y:
	c = 8839331
	goto a
w:
	c = 8869551
	goto a
t:
	c = 8758555
	goto a
s:
	c = 8494133
	goto a
r:
	c = 8459864
	goto a
v:
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+16))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c = R + 16
	goto a
n:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	q = p + 8
	r = O
	goto o
F:
	t = 2
	goto G
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
j:
	v = d + -16
	goto k
m:
	X = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9640(m, f, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn2662(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, x, b, y, z, A, B, o, C, D, E, h, i, F, p, q int32
	var r, G, s, c, e, H, j, k, t, u, l, I, J, v, K, w int32
	var L, N, f, g, d, O, P, Q, R, S, T, U, V int32
	n = 0
	x = m.G0
	b = x - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	Fn2376(m, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	B = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 156
	if A == 8 {
		goto d
	}
	o = 0
e:
	C = Fn9566(m, z, o, 8719932, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = *(*int32)(unsafe.Add(a, uint32(E)))
	i = h - 16
	Fn2376(m, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = h - 8
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+156))
	c = h - 12
	e = Fn25061(m, q, s, b+16, 64, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = b + 16
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 15 {
		f = e
		g = k
		d = j
		goto c
	}
	if e < 64 {
		f = e
		g = k
		d = j
		goto c
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	u = e + 1
	l = Fn9493(m, u, 2, t)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	v = Fn25061(m, J, s, l, u, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w <= 0 {
		goto g
	}
	Fn9443(m, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	f = v
	g = N
	d = j
c:
	*(*int32)(unsafe.Add(a, _consts[18])) = g
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < O {
		goto h
	}
	Q = Fn2370(m, d, f, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if b+16 != d {
		goto i
	}
j:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[18])) = T
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < U {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
b:
	m.G0 = b + 160
	return
a:
	return
d:
	o = l0 + 16
	goto e
f:
	r = 0
	Fn11878(m, r, 8598123, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
g:
	f = v
	g = w
	d = l
	goto c
h:
	Fn2384(m, i, 8783710)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	Fn9443(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto j
k:
	Fn2384(m, i, 9165533)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2758(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, y, z, A, B, C, D, E, F, G, g, l, H, n, I, o int32
	var J, K, L, N, O, P, i, p, j, q, d, Q, R, S, T, U int32
	var V, W, k, r, s, e, h, f, t, X, Y, Z, aa, u int32
	var c, v, ab, w, ac, ad, ae, af, ag, x int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c = base.I64_extend_i32_s(l1)
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if v <= c {
		goto e
	}
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	A = m.T0[z].(func(*base.Module, int32, int64, int32) int32)(m, b, c, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		h = -1
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = C
d:
	l = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g + l
	H = *(*int32)(unsafe.Add(a, uint32(b)+48))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(H+g<<(uint(l)%32)))))
	if n&63488 != 55296 {
		e = n
		goto b
	}
	Fn26986(m, b, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	J = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if J <= o {
		goto g
	}
	i = o
h:
	p = 1
	j = i + p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(q+i<<(uint(p)%32)))))
	if d&64512 != 55296 {
		e = d
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Q <= j {
		goto i
	}
	k = j
	r = q
j:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r+k<<1))))
	if s&64512 != 56320 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k + 1
	e = d<<10 + s - 56613888
b:
	h = e
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = h
	if h != -1 {
		goto k
	}
	u = -1
l:
	return u
m:
	w = c - v
	ac = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	if w <= ac {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	E = *(*int32)(unsafe.Add(a, uint32(D)+44))
	F = m.T0[E].(func(*base.Module, int32, int64) int32)(m, b, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = F
	goto d
e:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if c < ab {
		goto m
	}
	goto f
a:
	return 0
n:
	g = base.I32_wrap_i64(w)
	goto d
g:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+16))
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	N = m.T0[L].(func(*base.Module, int32, int64, int32) int32)(m, b, ad, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		h = -1
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+40))
	i = P
	goto h
i:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+16))
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	S = *(*int32)(unsafe.Add(a, uint32(R)+24))
	T = m.T0[S].(func(*base.Module, int32, int64, int32) int32)(m, b, ae, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		e = d
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+48))
	W = *(*int32)(unsafe.Add(a, uint32(b)+40))
	k = W
	r = V
	goto j
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	t = *(*int32)(unsafe.Add(a, uint32(f)+40))
	X = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if t <= X {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+52))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+40))
	ag = m.T0[Z].(func(*base.Module, int32) int64)(m, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	x = ag
p:
	u = base.I32_wrap_i64(x)
	goto l
o:
	af = *(*int64)(unsafe.Add(a, uint32(f)+32))
	x = af + base.I64_extend_i32_u(t)
	goto p
}
func Fn3437(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	B = Fn3357(m, z, A)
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
	o = Fn3357(m, l, n)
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
	Fn3119(m, u, b, 44)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2582
	return b + 1
n:
	Fn3370(m, l0)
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
	d = Fn3535(m, c, g)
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
	Fn3370(m, l0)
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
func Fn3622(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, J, b, n, o, K, i, L, N, p, q, O, c, j, r, s int32
	var t, P, u, v, w, x, y, z, A, Q, R, f, g, S, T, B int32
	var U, V, W, X, k, C, D, l, Y, E, F, G, h, H, Z, aa int32
	var ab, I, ac, e int32
	d = 0
	J = m.G0
	b = J - 528
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-3) <= 4294967293 {
		goto g
	}
	i = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 6 {
		goto h
	}
	p = 1
	q = Fn9547(m, i, p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if q != 0 {
		c = q
		goto d
	}
	u = i
	v = p
	w = 4
i:
	x = 9
	y = u
	z = w
	A = v
j:
	Fn9530(m, x, A, 0, z, y)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	m.G0 = b + 528
	return
b:
	g = Fn3621(m, f, 2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+20))
	B = T & 7
	if B != 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 4 < uint32(W-21) {
		goto f
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if X&2 == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto l
	}
	C = c + 16
	D = k
	l = C
m:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	E = D - base.B2i32(Y < -64)
	F = l + 1
	if uint32(F) < uint32(C+k) {
		D = E
		l = F
		goto m
	}
	e = E
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto e
n:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	f = R
	goto b
g:
	o = 1
	Fn9529(m, o, 2)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		x = o
		y = d
		z = d
		A = d
		goto j
	}
a:
	return
d:
	if n == 1 {
		f = d
		goto b
	}
	j = l0 - -64
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if r == 6 {
		goto n
	}
	if r == 1 {
		f = d
		goto b
	}
	s = 2
	t = Fn9547(m, j, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if t != 0 {
		f = t
		goto b
	}
	u = j
	v = s
	w = 5
	goto i
h:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	c = N
	goto d
k:
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = base.I32_div_u_s(U, B)
	e = V
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 16
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if G == h {
		e = h
		goto c
	}
	H = h
o:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+32))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+12, b+8, b+16, 128, b+4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	I = aa + H
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ac != 0 {
		H = I
		goto o
	}
	e = I
	goto c
l:
	e = 0
	goto c
}
func Fn3940(m *base.Module, l0 int32, l1 int32) int32 {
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
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[19]))))
	N = l1 + ar
m:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[19]))))
	O = N + at
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[19]))))
	P = O + av
k:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[19]))))
	Q = P + ax
j:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1-1))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[19]))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[19]))))
	R = az + (Q + aB)
	if 108 < uint32(R) {
		goto a
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(R)+uint32(_consts[20]))))
	if S < 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(S<<2)+uint32(_consts[21])))
	q = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aC = Fn28022(m, q)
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
	aF = Fn27873(m, i)
	a = m.M
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aH = Fn27873(m, aG)
	a = m.M
	Z = aF - aH
q:
	if Z == 0 {
		K = T
		goto f
	}
a:
	v = *(*int32)(unsafe.Add(a, _consts[21]))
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
	aD = Fn27873(m, c)
	a = m.M
	aE = Fn27873(m, t)
	a = m.M
	if aD != aE {
		h = b
		i = c
		goto b
	}
	goto v
r:
	w = v
	x = 25488420
w:
	j = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if j == 0 {
		goto g
	}
	aI = Fn28022(m, j)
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
	aL = Fn27873(m, l)
	a = m.M
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aN = Fn27873(m, aM)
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
	C = 25488416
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
	aO = Fn28022(m, n)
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
	aR = Fn27873(m, p)
	a = m.M
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aT = Fn27873(m, aS)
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
	aJ = Fn27873(m, e)
	a = m.M
	aK = Fn27873(m, A)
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
	aP = Fn27873(m, g)
	a = m.M
	aQ = Fn27873(m, I)
	a = m.M
	if aP != aQ {
		o = f
		p = g
		goto e
	}
	goto i
	goto i
}
func Fn4010(m *base.Module, l0 int32, l1 int32) {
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
	r = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 68
	if q == 8 {
		goto d
	}
	f = 0
e:
	s = Fn9566(m, p, f, 8556841, b+48)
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
	F = Fn28022(m, i)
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
	Fn11878(m, 0, 8916315, b)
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
	Fn11878(m, 0, 8895217, b+16)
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
	Fn11878(m, 0, 8895217, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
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
	Fn4099(m, U, Z, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4061(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, o, p, q, g, r, s, t, e, f, u, v, w, x, y int32
	var z, A, B, h, C, D, E, F, d, i, G, H, I, j, k, J int32
	var l, K, n, L, N, O, P, Q, R int32
	c = m.G0
	b = c + -64
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if p == 8 {
		goto c
	}
	g = 0
d:
	r = Fn9566(m, o, g, 9069318, c+-16)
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
	Fn9576(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if k != 0 {
		goto i
	}
	l = 9357320
j:
	Fn9603(m, l1, 8480112, 7, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if j != 0 {
		goto k
	}
	n = 9357320
l:
	Fn9603(m, l1, 8662724, 9, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn9603(m, l1, 8594873, 3, 9357320)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn9600(m, l1, 8736109, 10, I)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn9600(m, l1, 8735937, 10, H)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn9600(m, l1, 8618453, 6, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn9600(m, l1, 8790066, 5, 1)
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
	Fn11878(m, 0, 8916315, b)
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
	Fn11878(m, 0, 8895217, c+-48)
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
	Fn11878(m, 0, 8895217, c+-32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	i = 0
	Fn8929(m, i, 2, 8909490, i)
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
func Fn4138(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, o, p, q, h, r, s, t, u, v, i, w, x, j, y int32
	var k, z, l, A, e, f, B, C, D, E, F, G, H, g, I, J int32
	var K, d, L, N, n, O, P, Q, R, S, T, U, V, W, X int32
	c = m.G0
	b = c + -64
	m.G0 = b
	if l2 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	v = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -8
	if u == 8 {
		goto e
	}
	i = 0
f:
	w = Fn9566(m, t, i, 8702598, c+-32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if 4294967292 < uint32(j-4) {
		l = j
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if y == 8 {
		goto g
	}
	k = 2
h:
	Fn9538(m, k, 9091036, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(E) <= 1 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(g)+48))
	m.T0[I].(func(*base.Module, int32, int32, int32))(m, g, l, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if K&1 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+856))
	N = *(*int32)(unsafe.Add(a, uint32(L)+68))
	n = m.T0[N].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+856))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+76))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+856))
	U = *(*int32)(unsafe.Add(a, uint32(T)+72))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn4099(m, R, n, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if p == 8 {
		goto k
	}
	h = 0
l:
	r = Fn9566(m, o, h, 9069318, c+-16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	l = l2
	goto c
k:
	h = l0 + 16
	goto l
a:
	return
e:
	i = l0 + 16
	goto f
g:
	k = 1
	goto h
i:
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	Fn11878(m, 0, 8916315, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
j:
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	Fn11878(m, 0, 8895217, c+-48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4348(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn9547(m, g, 1)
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
	Fn9530(m, p, r, 0, s, q)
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
	I = int32(*(*uint16)(unsafe.Add(a, _consts[25])))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(I)
	J = *(*int32)(unsafe.Add(a, _consts[26]))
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
	Fn9529(m, 0, j)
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
	Fn11878(m, 0, 8895041, d)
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
	Fn11215(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto j
o:
	Fn11600(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
k:
	Fn4331(m, b, 0, 9205610, 9257093)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
l:
	T = Fn28015(m, b+32, 9211274)
	a = m.M
	if T != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
p:
	Fn4332(m, b, 0)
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
func Fn4360(m *base.Module, l0 int32, l1 int32) {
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
	Fn9443(m, c)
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
	Fn9443(m, d)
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
	Fn9443(m, e)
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
	Fn9443(m, f)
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
	Fn11320(m, j)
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
	Fn9443(m, k)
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
	Fn11320(m, l)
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
	Fn28045(m, n)
	a = m.M
h:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if O&1 != 0 {
		goto w
	}
	Fn9443(m, l0)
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
	Fn11215(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	goto k
x:
	Fn11600(m, b)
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
	Fn28045(m, c)
	a = m.M
	goto c
p:
	Fn28045(m, d)
	a = m.M
	goto d
q:
	Fn28045(m, e)
	a = m.M
	goto e
r:
	Fn28045(m, f)
	a = m.M
	goto f
s:
	Fn11805(m, l0+72)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto t
u:
	Fn28045(m, k)
	a = m.M
	goto g
v:
	Fn9443(m, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto h
w:
	Fn28045(m, l0)
	a = m.M
	return
}
func Fn4459(m *base.Module, l0 int32, l1 int32) {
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
	s = Fn9565(m, r, 9053415, c+16)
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
	y = int32(*(*uint16)(unsafe.Add(a, _consts[25])))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(y)
	z = *(*int32)(unsafe.Add(a, _consts[26]))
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
	g = Fn27198(m, l, o+16, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if g == 0 {
		goto h
	}
	e = Fn28022(m, g)
	a = m.M
	f = Fn9490(m, e&-8+24)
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
	Fn28045(m, g)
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
	Fn11878(m, 0, 8895041, c)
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
	Fn11215(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto f
k:
	Fn11600(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
g:
	n = 0
	Fn11878(m, n, 8916859, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
h:
	h = 0
	Fn4470(m, b, h, 7, h, h, 8982593, 83)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn28015(m, b+32, 9211274)
	a = m.M
	if K == 0 {
		goto b
	}
	Fn4332(m, b, 0)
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
func Fn4608(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[27]))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 8 {
		goto h
	}
	p = c
i:
	if p != 0 {
		goto j
	}
	Fn9530(m, 9, 1, 0, 18, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
g:
	Fn9529(m, 1, 3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto b
	}
a:
	return
c:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ab = Fn4606(m, l1, e, aa, k, j)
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
	W = Fn9553(m, r, b+8, 3)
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
	Fn9530(m, 3, 1, T+16, 0, e)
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
	N = *(*int32)(unsafe.Add(a, _consts[27]))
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
	Q = Fn9553(m, q, b+12, 2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		i = 0
		goto f
	}
	Fn9530(m, 9, 2, 0, 1, q)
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
	Fn9530(m, 9, 3, E, E, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4755(m *base.Module, l0 int32, l1 int32) {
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
	H = Fn9565(m, G, 9067644, d+-16)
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
	P = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if P != 1 {
		goto d
	}
	if r&128 != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[29]))
	s = 0
	R = Fn10008(m, Q, s, 8402222, s)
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
	L = *(*int32)(unsafe.Add(a, _consts[30]))
	q = 0
	N = Fn10008(m, L, q, 8490653, q)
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
	T = Fn4885(m, e)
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
	W = *(*int32)(unsafe.Add(a, _consts[31]))
	X = Fn10008(m, W, 0, 8787984, d+-32)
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
	ae = Fn28009(m, g+16, c+16, z)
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
	ag = *(*int32)(unsafe.Add(a, _consts[30]))
	ah = Fn10008(m, ag, 0, 8906124, b)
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
	an = Fn4823(m, am, d+-8)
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
	Z = Fn11774(m, c)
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
	ap = *(*int32)(unsafe.Add(a, _consts[31]))
	aq = Fn10008(m, ap, 0, 8580673, d+-48)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9443(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4876(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn4875(m, l)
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
	e = Fn4875(m, f)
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
	o = Fn4875(m, n)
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
	H = *(*int32)(unsafe.Add(a, _consts[32]))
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
	z = Fn9269(m, ac, 8992232, 16, y, y)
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
	R = Fn8912(m, Q+16)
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
	g = Fn9269(m, T+16, 8992232, 18, w, w)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+229)))
	if V&1 == 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, _consts[32]))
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
	O = *(*int32)(unsafe.Add(a, _consts[32]))
	P = *(*int32)(unsafe.Add(a, uint32(c)+224))
	u = O + P*12
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = g
	return g
}
func Fn5463(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = Fn5449(m, l0, b+16, 4095, b+12)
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
	W = *(*int32)(unsafe.Add(a, _consts[33]))
	X = Fn10008(m, W, 0, 9320325, b)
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
	U = Fn9500(m, b+16, e)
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
	R = Fn5457(m, l0, o)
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
	Fn5474(m, l0)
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
	Fn9443(m, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	goto s
v:
	Fn28045(m, g)
	a = m.M
	goto c
t:
	h = Fn9490(m, f&2147483640+24)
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
func Fn5469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, b, h, l, n, e, o, c, f, p, d, q, i, r, s, j int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, g int32
	var I int64
	_, _, _ = v, A, G
	k = m.G0
	b = k - 32
	m.G0 = b
	h = -1
	l = Fn5456(m, l1, b+28, b+24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l < 0 {
		g = h
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch e - 36 {
	case 0:
		goto d
	default:
	case 6:
		goto e
	case 7, 9:
		goto f
	case 22:
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	z = *(*int32)(unsafe.Add(a, _consts[33]))
	A = Fn10008(m, z, 0, 9320280, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = h
c:
	m.G0 = b + 32
	return g
a:
	return 0
b:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+120)))
	if D == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	G = Fn11309(m, F, b+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
i:
	g = 0
	goto c
f:
	Fn5516(m, l1, e, l2, b+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 <= j {
		goto j
	}
	if l3 != 0 {
		goto k
	}
	x = Fn11261(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	goto b
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = Fn5457(m, l1, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f == 0 {
		goto l
	}
	d = Fn9490(m, c&-8+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto m
	}
n:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	Fn9443(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	goto b
m:
	base.MemoryCopy(m, i, f, c)
	goto n
j:
	t = Fn11261(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	v = Fn5514(m, l1, base.I64_extend_i32_u(j), l2, b+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	goto b
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	I = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto i
}
func Fn5585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = Fn9490(m, c)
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
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32((aI^int32(uint32(v&65280)>>(uint(W)%32)))<<1)+uint32(_consts[34]))))
	f = aJ ^ v<<(uint(W)%32)
b:
	ap = Fn11418(m, 8820396, 22)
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
	aY = Fn5476(m, as, as, b+28, 9014816, 8552984, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(a1)
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a3 = Fn5932(m, g, base.I32_extend16_s(f&16383), a2, aY)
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
	Fn9443(m, a6)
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
	aT = int32(*(*uint16)(unsafe.Add(a, uint32((aS^int32(uint32(F&65280)>>(uint(ao)%32)))<<1)+uint32(_consts[34]))))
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
	aO = int32(*(*uint16)(unsafe.Add(a, uint32((aN^int32(uint32(z&65280)>>(uint(af)%32)))<<1)+uint32(_consts[34]))))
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
	R = int32(*(*uint16)(unsafe.Add(a, uint32((aG^int32(uint32(s&Q)>>(uint(k)%32)))<<(uint(t)%32))+uint32(_consts[34]))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32((aF^int32(uint32((R^s<<(uint(k)%32))&Q)>>(uint(k)%32)))<<(uint(t)%32))+uint32(_consts[34]))))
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
	aa = int32(*(*uint16)(unsafe.Add(a, uint32((aL^int32(uint32(w&Z)>>(uint(n)%32)))<<(uint(x)%32))+uint32(_consts[34]))))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32((aK^int32(uint32((aa^w<<(uint(n)%32))&Z)>>(uint(n)%32)))<<(uint(x)%32))+uint32(_consts[34]))))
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
	ak = int32(*(*uint16)(unsafe.Add(a, uint32((aP^int32(uint32(B&aj)>>(uint(o)%32)))<<(uint(C)%32))+uint32(_consts[34]))))
	al = 2
	D = A + al
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((ak^B<<(uint(o)%32))&aj)>>(uint(o)%32))^aQ)<<(uint(C)%32))+uint32(_consts[34]))))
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
	Fn8929(m, aq, 8, 8553912, aq)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ar = 1440
	goto r
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9443(m, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	at = Fn5911(m, g, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if at == 0 {
		G = -1
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	Fn5910(m, at, 1)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	if a5 == 0 {
		goto G
	}
	goto t
H:
	au = -1
	goto I
}
func Fn5612(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, q, b, r, s, t, h, u, v, i, w, x, d, c, y, z int32
	var A, B, C, D, E, j, e, f, k, F, G, H, I, l, J, K int32
	var n, L, N, o, O, p, P, Q int32
	var R int64
	_ = G
	g = 0
	q = m.G0
	b = q - 80
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	t = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 12
	if s == 8 {
		goto d
	}
	h = g
e:
	u = Fn9566(m, r, h, 8719932, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if w == 8 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 80
	return
d:
	h = l0 + 16
	goto e
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	c = Fn9465(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(z)
	R = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = R
	A = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	C = Fn11261(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < E {
		goto j
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	p = O - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11804(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	d = *(*int32)(unsafe.Add(a, uint32(x-8)))
	if d != 0 {
		goto i
	}
	goto h
j:
	j = 0
	e = j
	f = j
	k = g
k:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = Fn10036(m, F+e, b+40, b - -64, 1, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(I+f)))
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn9584(m, l1, l+16, J, b - -64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = k + 1
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if n < L {
		e = e + 16
		f = f + 4
		k = n
		goto k
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if N == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5614(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, q, b, r, s, t, h, u, v, i, w, x, d, c, y, z int32
	var A, B, C, D, E, F, j, e, f, k, G, H, I, J, l, K int32
	var L, n, N, O, o, P, p, Q, R int32
	_ = H
	g = 0
	q = m.G0
	b = q - 80
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	t = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 12
	if s == 8 {
		goto d
	}
	h = g
e:
	u = Fn9566(m, r, h, 8719932, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if w == 8 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 80
	return
d:
	h = l0 + 16
	goto e
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	c = Fn9464(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(z)
	A = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	B = int32(*(*uint16)(unsafe.Add(a, _consts[40])))
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	D = Fn11261(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < F {
		goto j
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	p = P - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11804(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	d = *(*int32)(unsafe.Add(a, uint32(x-8)))
	if d != 0 {
		goto i
	}
	goto h
j:
	j = 0
	e = j
	f = j
	k = g
k:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = Fn10036(m, G+e, b+40, b - -64, 1, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(J+f)))
	K = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn9584(m, l1, l+16, K, b - -64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = k + 1
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if n < N {
		e = e + 16
		f = f + 4
		k = n
		goto k
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if O == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn6134(m *base.Module, l0 int32, l1 int32) {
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
	Fn6135(m, c+8, j, n, 9357320)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, _consts[43]))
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
	Fn9528(m)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto c
	}
a:
	return
f:
	k = *(*int32)(unsafe.Add(a, _consts[41]))
	if k != 0 {
		goto l
	}
m:
	l = 0
	Fn11878(m, l, 8491231, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
l:
	w = *(*int32)(unsafe.Add(a, uint32(k)+16))
	x = *(*int32)(unsafe.Add(a, _consts[42]))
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
	e = Fn9495(m, b, 1, d, 24)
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
	f = Fn9490(m, d&-8+24)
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
func Fn6266(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, y, c, j, z, A, k, B, C, D, E, F, l int32
	var G, g, d, h, H, I, i, e, J, n, o, p, K, L, q, N int32
	var O, P, Q, f, r, R, s, S, T, U, V, t, u, W int32
	_, _ = S, U
	v = m.G0
	b = v - 16
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(y-16)))
	if c == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if D == 0 {
		goto h
	}
	E = Fn11261(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if G == 0 {
		goto b
	}
	g = l
	d = 0
	h = 32
i:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(I) <= uint32(d) {
		f = -1
		goto c
	}
	i = g + d*24
	e = *(*int32)(unsafe.Add(a, uint32(i)+40))
	J = *(*int32)(unsafe.Add(a, uint32(i)+44))
	n = *(*int32)(unsafe.Add(a, uint32(i)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if n&65280 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o&15 != 8 {
		goto j
	}
	p = 0
k:
	if p == 0 {
		goto l
	}
	Fn11809(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	q = 0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if N != 11 {
		f = q
		goto c
	}
	O = Fn10035(m, b, H)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		f = q
		goto c
	}
	Fn11805(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = -1
c:
	if f == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(R+h)))
	if s != 0 {
		goto m
	}
	U = Fn11308(m, r, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	t = d + 1
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if uint32(t) < uint32(W) {
		g = u
		d = t
		h = h + 24
		goto i
	}
b:
	m.G0 = b + 16
	return
f:
	Fn9528(m)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto b
	}
a:
	return
g:
	j = *(*int32)(unsafe.Add(a, _consts[41]))
	if j != 0 {
		goto n
	}
o:
	k = 0
	Fn11878(m, k, 8491231, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
n:
	z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	A = *(*int32)(unsafe.Add(a, _consts[42]))
	if z == A {
		goto b
	}
	goto o
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
	goto b
j:
	p = o & 128
	goto k
l:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = K + 1
	goto d
m:
	S = Fn11292(m, r, s, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6329(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn9565(m, k, 9291202, b+32)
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
	p = *(*int32)(unsafe.Add(a, _consts[45]))
	if p == 2 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if t != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8827883
	u = Fn9116(m, b+48, 256, 8462247, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn6320(m, b+48)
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
	f = *(*int32)(unsafe.Add(a, _consts[44]))
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	e = Fn9490(m, d&-8+24)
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
	c = Fn9465(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(A)
	I = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	B = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	D = Fn11415(m, c, C)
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
	Fn9443(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8827883
	q = Fn9116(m, b+48, 256, 8776953, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn6322(m, 2, b+48)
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
func Fn6502(m *base.Module, l0 int32, l1 int32) {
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
	aa = Fn9565(m, Z, 8514543, b)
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
	f = Fn9490(m, y&-8+24)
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
	ac = *(*int32)(unsafe.Add(a, _consts[41]))
	Fn6481(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
d:
	af = *(*int32)(unsafe.Add(a, _consts[49]))
	Fn9541(m, af, 2, 8749086, 0)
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
	ai = Fn27418(m, c - -64, B, B, 24)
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
	Fn27415(m, d, q)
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
	Fn27415(m, e, t)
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
	as = Fn27420(m, c - -64, c+32, 24)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	P = 32
	au = Fn27404(m, z, p+P, R-32, c+P, p, x)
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
	Fn9443(m, f)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn6763(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn6726(m, j)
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
	D = Fn9575(m, l1, C, 2, b, 0)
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
	Fn9443(m, H)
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
	d = Fn28022(m, h)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c-4124)))
	if i == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if o == 0 {
		goto d
	}
	J = Fn11788(m, i+16, o, b+47, 1, h, d)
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
	Fn9528(m)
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
func Fn6834(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, d, t, u, v, e, i, c, l, w, x, y, n, f, j, o int32
	var g, b, h, k, z, A, B, p, C, D, q, E, F, G, r, H int32
	var I, J int32
	s = m.G0
	d = s - 16
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	u = Fn9565(m, t, 8720096, d)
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
	w = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn9541(m, w, 1, 8846060, 0)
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
	I = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn9541(m, I, 1, 8480791, 0)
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
	Fn11805(m, b+8)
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
	Fn9443(m, b)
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
	Fn9443(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7016(m *base.Module, l0 int32, l1 int32) {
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
	H = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
a:
	m.G0 = d + 16
	return
c:
	Fn9528(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto a
	}
b:
	return
d:
	j = 0
	Fn11878(m, j, 8923822, j)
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
	u = *(*int32)(unsafe.Add(a, _consts[30]))
	v = Fn10008(m, u, 0, 9231488, d)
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
	Fn11647(m, l1)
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
	Fn11647(m, l1)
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
func Fn7130(m *base.Module, l0 int32, l1 int32) {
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
	L = Fn9553(m, o, c+12, w)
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
	Fn11347(m, g, d, 0)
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
	Fn9530(m, j, l, 0, k, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto r
e:
	q = 1
	Fn9529(m, q, 2)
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
	u = Fn11286(m, e)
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
	Fn11346(m, g, 309, d, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7136(m *base.Module, l0 int32, l1 int32) {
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
	L = Fn9553(m, o, c+12, w)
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
	Fn11347(m, g, d, 0)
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
	Fn9530(m, j, l, 0, k, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto r
e:
	q = 1
	Fn9529(m, q, 2)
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
	u = Fn11286(m, e)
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
	Fn11346(m, g, 309, d, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7144(m *base.Module, l0 int32, l1 int32) {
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
	L = Fn9553(m, o, c+12, w)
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
	Fn11347(m, g, d, 1)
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
	Fn9530(m, j, l, 0, k, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto r
e:
	q = 1
	Fn9529(m, q, 2)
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
	u = Fn11286(m, e)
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
	Fn11346(m, g, 309, d, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7145(m *base.Module, l0 int32, l1 int32) {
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
	L = Fn9553(m, o, c+12, w)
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
	Fn11347(m, g, d, 1)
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
	Fn9530(m, j, l, 0, k, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto r
e:
	q = 1
	Fn9529(m, q, 2)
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
	u = Fn11286(m, e)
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
	Fn11346(m, g, 309, d, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7146(m *base.Module, l0 int32, l1 int32) {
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
	L = Fn9553(m, o, c+12, w)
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
	Fn11347(m, g, d, 0)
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
	Fn9530(m, j, l, 0, k, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto r
e:
	q = 1
	Fn9529(m, q, 2)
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
	u = Fn11286(m, e)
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
	Fn11346(m, g, 309, d, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7154(m *base.Module, l0 int32, l1 int32) {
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
	L = Fn9553(m, o, c+12, w)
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
	Fn11347(m, g, d, 0)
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
	Fn9530(m, j, l, 0, k, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto r
e:
	q = 1
	Fn9529(m, q, 2)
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
	u = Fn11286(m, e)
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
	Fn11346(m, g, 309, d, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7235(m *base.Module, l0 int32, l1 int32) int32 {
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
		N = Fn28009(m, p, w, L)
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
func Fn7276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	X = Fn7945(m, A, B, J, K, l2)
	a = m.M
	m.G0 = b + 32
	return X
}
func Fn7317(m *base.Module, l0 int32, l1 int32) {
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
	J = Fn9633(m, s, b+32, b+12, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto h
	}
	Fn9628(m, b+12)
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
	Y = Fn10037(m, b+32, b+12)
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
	Fn9529(m, r, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = 0
	Fn9530(m, 1, g, g, g, g)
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
	Fn9530(m, t, 1, j, u, s)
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
	Fn9530(m, 9, 2, P, 6, l0 - -64)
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
	Fn9486(m, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7368(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn9547(m, e, k)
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
	p = Fn9547(m, f, o)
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
	Fn9530(m, v, u, 0, s, t)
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
	h = Fn7367(m, n+16, b)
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
	Fn9529(m, j, j)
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
	c = Fn9464(m)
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
func Fn7456(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, q, L, r, N, d, s, O, t, P, e, u, Q, v, w, f int32
	var x, y, b, g, z, h, R, S, A, i, j, k, B, C, D, l int32
	var E, n, T, U, V, W, X, F, G, o, H, I, p, J, K int32
	c = *(*int32)(unsafe.Add(a, _consts[51]))
	if c != 0 {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, _consts[52]))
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
	Fn9443(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
a:
	*(*int32)(unsafe.Add(a, _consts[51])) = 0
	goto h
m:
	Fn28045(m, c)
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
	Fn9443(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
b:
	*(*int32)(unsafe.Add(a, _consts[52])) = 0
	goto j
n:
	Fn28045(m, d)
	a = m.M
	goto b
k:
	if l1 != 0 {
		goto o
	}
	o = 0
p:
	H = o << 2
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[53])))
	if I != 0 {
		goto q
	}
e:
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[53]))) = 0
	K = o + 1
	if K != 1024 {
		o = K
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 0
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
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[53])))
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
	h = x + 25644524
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
	W = *(*int32)(unsafe.Add(a, _consts[54]))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	F = W - (l2 + X) - 34
A:
	*(*int32)(unsafe.Add(a, _consts[54])) = F
	Fn28045(m, b)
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
	V = *(*int32)(unsafe.Add(a, _consts[54]))
	F = V - l2 - 33
	goto A
q:
	p = I
C:
	J = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn28045(m, p)
	a = m.M
	if J != 0 {
		p = J
		goto C
	}
	goto e
	goto e
}
func Fn7861(m *base.Module, l0 int32, l1 int32) {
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
	B = Fn9547(m, p, A)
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
	Fn9530(m, L, K, 0, I, J)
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
	c = Fn9490(m, f&-8+24)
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
	Fn9529(m, 1, 2)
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
	aj = Fn9553(m, q, e+12, E)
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
	Fn9538(m, 2, 9207156, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn9443(m, c)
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
func Fn7989(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, p, g, k, d, c, q, r, s, t, h, l, u, n, v, w int32
	var i, x, e, y, z, j, f, A, o, B, C int32
	b = Fn9493(m, 3, l1, 24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1 * 3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	g = b + 16
	if l1 != 0 {
		goto e
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(w)
	i = 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x != 1 {
		j = i
		goto c
	}
	e = Fn9495(m, b, 1, i, 24)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
		z = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = z & -513
		return e
	}
b:
	return 0
c:
	f = Fn9490(m, j&-8+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	o = j + 1
	if o != 0 {
		goto g
	}
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if B&64 == 0 {
		goto i
	}
j:
	return f
e:
	k = l0
	d = g
k:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if c == 32 {
		goto l
	}
	if uint32((c-58)&255) < 7 {
		goto a
	}
	if base.B2i32(uint32(c) < 48)&base.B2i32(uint32((c-47)&255) < 254) != 0 {
		goto a
	}
	if 122 < uint32(c) {
		goto a
	}
	if base.B2i32(c == 95)|base.B2i32(uint32((c-97)&255) < 250) != 0 {
		goto m
	}
a:
	r = 37
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c&15)+uint32(_consts[55]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(s)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>4))+uint32(_consts[55]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(t)
	h = d + 3
n:
	l = k + 1
	if uint32(l) < uint32(l0+l1) {
		k = l
		d = h
		goto k
	}
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(u)
	n = h - g
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v&64 != 0 {
		j = n
		goto c
	}
	i = n
	goto f
d:
	h = d + 1
	goto n
l:
	q = 43
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(q)
	goto d
m:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(c)
	goto d
g:
	base.MemoryCopy(m, f+16, g, o)
	goto h
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = C - 1
	goto j
}
func Fn7994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	z = Fn11745(m, l0, i, 0)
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
	Fn11874(m, 1, 9229755, d)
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
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b&15)+uint32(_consts[55]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>4))+uint32(_consts[55]))))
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
func Fn8125(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn11544(m, f+g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = Fn11286(m, o)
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
	as = *(*int32)(unsafe.Add(a, _consts[56]))
	at = *(*int32)(unsafe.Add(a, uint32(as)+164))
	au = Fn11293(m, c, at, b)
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
	Fn9528(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto s
	}
a:
	return
f:
	u = *(*int32)(unsafe.Add(a, _consts[56]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+128))
	w = Fn11293(m, c, v, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto g
h:
	B = *(*int32)(unsafe.Add(a, _consts[56]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+144))
	D = Fn11293(m, c, C, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto i
j:
	I = *(*int32)(unsafe.Add(a, _consts[56]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+152))
	K = Fn11293(m, c, J, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto k
l:
	Q = *(*int32)(unsafe.Add(a, _consts[56]))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+132))
	S = Fn11293(m, c, R, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto m
n:
	X = *(*int32)(unsafe.Add(a, _consts[56]))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+136))
	Z = Fn11293(m, c, Y, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto o
p:
	ae = *(*int32)(unsafe.Add(a, _consts[56]))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+156))
	ag = Fn11293(m, c, af, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto q
r:
	al = *(*int32)(unsafe.Add(a, _consts[56]))
	am = *(*int32)(unsafe.Add(a, uint32(al)+160))
	an = Fn11293(m, c, am, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8403(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	y = Fn9565(m, x, 9289132, b)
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
	Fn9543(m, 1)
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
	Fn11878(m, u, 8765324, u)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
c:
	Fn12893(m, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = 0
	Fn8929(m, v, 2, 8515429, v)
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
	V = Fn12837(m, n, q)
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
	E = Fn12909(m, d, j)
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
	G = 25697564
	H = *(*int32)(unsafe.Add(a, _consts[57]))
	g = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = g
	I = 25697552
	J = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = g
	K = 25697568
	L = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = g
	N = 25697572
	O = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = 0
	P = 25697560
	p = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = 1
	h = Fn12911(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn12910(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = H
	*(*int32)(unsafe.Add(a, _consts[58])) = J
	*(*int32)(unsafe.Add(a, _consts[59])) = L
	*(*int32)(unsafe.Add(a, _consts[60])) = O
	*(*int32)(unsafe.Add(a, _consts[61])) = p
	if p == 0 {
		goto m
	}
n:
	if h == 0 {
		f = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	T = Fn12837(m, S, h)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = h
	r = T
	goto h
k:
	o = Fn1159(m, d, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o == 0 {
		f = c
		goto c
	}
	C = Fn12908(m, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = C
	goto l
m:
	*(*int32)(unsafe.Add(a, _consts[62])) = 1
	goto n
i:
	f = i
	goto c
j:
	Fn12893(m, t)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn9014(m *base.Module, l0 int32, l1 int32) {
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
	s = *(*int32)(unsafe.Add(a, _consts[63]))
	if s == 0 {
		goto h
	}
	u = m.G0
	b = u - 48
	m.G0 = b
	h = -1
	g = *(*int32)(unsafe.Add(a, _consts[63]))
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
	w = Fn8993(m, g, b+12)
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
	A = 25635888
	B = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = B - 1
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	k = *(*int32)(unsafe.Add(a, _consts[65]))
	if k&1048576 != 0 {
		goto i
	}
	if k&2 != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[66]))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, j, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	G = Fn11755(m, 25635888, 25635904)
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
	Fn9443(m, l)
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
	Fn9443(m, n)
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
	Fn9528(m)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto c
	}
a:
	return
h:
	Fn8929(m, 8704738, 8, 8740030, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
i:
	Fn8991(m, j, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
j:
	o = *(*int32)(unsafe.Add(a, _consts[63]))
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	O = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 16
	Fn8929(m, 8704738, 8, 9242689, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn9066(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, d, l, y, z, A, B, n, c, C, i, o, j, D, k int32
	var E, F, p, G, q, r, s, e, H, I, J, t, K, L, f, N int32
	var O, u, P, Q, R, S, T, g, U, V, v, W, w, X int32
	var h int64
	_, _ = E, S
	x = m.G0
	b = x - 1056
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[67]))
	if d == 0 {
		goto a
	}
	l = 0
	y = Fn9253(m, d, l, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = h
	A = Fn9242(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 0 {
		goto c
	}
e:
	n = 1024
	base.MemoryFill(m, b, int32(0), n)
	c = Fn9240(m, d, b, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if c <= 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	if i != 0 {
		goto f
	}
	k = c
g:
	E = Fn11745(m, b+1024, k, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	G = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = p
	r = k
	s = G
h:
	if c != 0 {
		goto i
	}
j:
	e = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	H = *(*int32)(unsafe.Add(a, _consts[68]))
	if H != 0 {
		goto k
	}
	K = Fn9067(m, l1, b+1024, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K != 0 {
		goto l
	}
	if c != 1024 {
		goto c
	}
	P = Fn9242(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == 0 {
		goto e
	}
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	if R == 0 {
		goto a
	}
	S = Fn9067(m, l1, b+1024, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	if g == 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if U&64 != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	v = V - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto a
	}
	Fn9443(m, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
a:
	m.G0 = b + 1056
	return
b:
	return
d:
	Fn9443(m, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto a
f:
	o = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = o + c
	D = *(*int32)(unsafe.Add(a, uint32(b)+1028))
	if uint32(j) < uint32(D) {
		q = i
		r = j
		s = o
		goto h
	}
	k = j
	goto g
i:
	base.MemoryCopy(m, q+s+16, b, c)
	goto j
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if I&64 != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	t = J - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto a
	}
	w = e
	goto d
l:
	f = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	if f == 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if N&64 != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	u = O - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u == 0 {
		w = f
		goto d
	}
	goto a
	goto a
}
func Fn9618(m *base.Module, l0 int32) {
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
	Fn11326(m, 25642860, 8534, c+12)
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
	x = *(*int32)(unsafe.Add(a, _consts[69]))
	Fn11326(m, x, 7414, d+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.G0 = d + 16
	g = *(*int32)(unsafe.Add(a, _consts[70]))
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
	F = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn11315(m, F, b)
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
	Fn11414(m, Q, 2)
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
	Fn9610(m, o, -1, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[71]))
	Fn11326(m, X, 7303, l0)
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
func Fn9779(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, d, z, g, A, B, C, j, D, k, E, F, e, c, l int32
	var n, G, o, H, h, I, J, p, K, q, L, r, s, N, O, P int32
	var Q, R, S, T, U, f, t, u, v, w, i, x, V int32
	y = m.G0
	b = y - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if z == 6 {
		e = l1
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	if g&65280 != 0 {
		goto h
	}
	j = g
i:
	if j&255 == 6 {
		goto j
	}
	k = Fn9559(m, b, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if k != 0 {
		e = b
		c = k
		goto b
	}
	Fn9535(m, 1, 4, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	x = b
k:
	Fn11805(m, x)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
l:
	m.G0 = b + 16
	return
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if l == 3 {
		h = 1
		goto d
	}
	if l != 2 {
		goto m
	}
	h = 0
d:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if I&32 == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[72]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(J) <= uint32(int32(uint32(p-1)>>2)) {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[73]))
	q = *(*int32)(unsafe.Add(a, uint32(K+p)))
	if q == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if L&11 == 8 {
		goto n
	}
	r = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
e:
	if e != b {
		goto l
	}
	x = e
	goto k
h:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	j = C
	goto i
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	e = b
	c = D
	goto b
a:
	return
m:
	n = Fn9551(m, l2, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if n != 2 {
		goto p
	}
	o = 2
	Fn9535(m, o, o, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
p:
	h = base.B2i32(n != 0)
	goto d
c:
	if h == 0 {
		goto q
	}
	T = Fn10044(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = T
f:
	t = 2
	if f == 0 {
		i = t
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if u&8 == 0 {
		i = t
		goto g
	}
	v = 3
	if u&v != 0 {
		goto r
	}
	w = v
s:
	i = w
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	goto e
n:
	r = 3
	goto o
q:
	s = *(*int32)(unsafe.Add(a, _consts[70]))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if N == 92 {
		goto t
	}
	R = Fn11259(m, s, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = R
	goto f
t:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = Fn11257(m, s, c+17, O-1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = P
	goto f
r:
	w = 2
	goto s
}
func Fn9813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, D, c, f, E, o, p, F, q, G, r, H, I, s, J, k int32
	var e, h, K, t, L, l, n, u, v, w, i, x, j, y, N, O int32
	var P, Q, R, S, d, T, U, V, W, z, A, B, X, C, Y, b int32
	g = 0
	D = m.G0
	c = D - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if f&8388608 == g {
		goto h
	}
	if l1 == 0 {
		goto f
	}
	if f&16 == 0 {
		goto g
	}
i:
	p = 0
	Fn11872(m, 2, 9161462, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	b = p
a:
	m.G0 = c + 32
	return b
b:
	if l2 == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l2 == T {
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if U != 1 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	Fn11872(m, 2, 9161744, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	b = 0
	goto a
g:
	k = 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if e == 0 {
		d = k
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h == e {
		d = k
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if K&1 != 0 {
		goto j
	}
	w = h
k:
	i = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = base.B2i32(i == e)
	if i == e {
		j = x
		goto e
	}
	if i != 0 {
		w = i
		goto k
	}
	j = x
e:
	y = j
l:
	if y != 0 {
		d = k
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	Fn11872(m, 2, 9161827, c+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	b = 0
	goto a
m:
	if f&131072 == 0 {
		d = g
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if I == 0 {
		d = g
		goto b
	}
	s = 0
	Fn11872(m, 2, 9161302, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	b = s
	goto a
f:
	q = 1
	if f&16 != 0 {
		d = q
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if G == 0 {
		d = q
		goto b
	}
	r = 0
	Fn11872(m, 2, 9161621, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	b = r
	goto a
n:
	if o == 0 {
		goto m
	}
	goto f
h:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = E & 536870912
	if l1 == 0 {
		goto n
	}
	if f&16 != 0 {
		goto i
	}
	if o == 0 {
		d = g
		goto b
	}
	goto g
c:
	return 0
j:
	t = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if t == 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+288))
	l = L
	n = t - 1
p:
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	v = base.B2i32(u == e)
	if u == e {
		j = v
		goto e
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto p
	}
	j = v
	goto e
o:
	y = 0
	goto l
d:
	z = 1
	if d == 0 {
		b = z
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l2 == A {
		b = z
		goto a
	}
	if A == 0 {
		goto q
	}
	C = 0
	Fn11872(m, 2, 9161538, C)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	b = C
	goto a
q:
	B = 0
	Fn11872(m, 2, 9161377, B)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	b = B
	goto a
}
func Fn9837(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, W, d, b, h, i, X, C, f, D, n, c, j, o, Y, p int32
	var q, E, Z, F, aa, G, r, H, s, I, k, ab, ac, J, t, u int32
	var K, ad, L, ae, N, v, O, w, af, e, ag, P, x, y, Q, ah int32
	var R, ai, S, z, T, A, aj, B, U, V, ak, al, g, am, an int32
	l = 0
	W = m.G0
	d = W - 32
	m.G0 = d
	b = l0 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == l {
		f = l
		goto c
	}
	i = h
i:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i+(b-1)))))
	if 92 != X {
		goto j
	}
	f = b + i - 1
c:
	D = f + 1
	if f != 0 {
		goto k
	}
	n = b
l:
	if f != 0 {
		goto m
	}
	c = h
n:
	j = 23142872
	o = 8705109
o:
	Y = *(*int32)(unsafe.Add(a, uint32(j-4)))
	if Y == c {
		goto p
	}
q:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if I != 0 {
		j = j + 8
		o = I
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch k {
	case 0:
		goto a
	case 1:
		goto r
	default:
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(k+b-2))))
	if ac == 24412 {
		g = 9184112
		goto b
	}
	if k == 3 {
		goto s
	}
	e = k
t:
	if 4 <= uint32(e) {
		goto u
	}
	if e == 2 {
		goto v
	}
	B = e
w:
	if uint32(B) < 3 {
		goto a
	}
	U = B
x:
	V = U + b - 3
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(V+2))))
	if ak^26972|(al^115) != 0 {
		goto a
	}
y:
	g = 9175141
b:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	Fn11872(m, 8192, g, d+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto d
	}
a:
	m.G0 = d + 32
	return
j:
	C = i - 1
	if C != 0 {
		i = C
		goto i
	}
	f = l
	goto c
k:
	n = D
	goto l
m:
	c = h + b - D
	goto n
z:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	Fn11874(m, 64, 8898230, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if n == o {
		goto A
	}
	if c == 0 {
		goto e
	}
	p = n
	q = o
	E = c
B:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[74]))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[74]))))
	if F == G {
		goto C
	}
	s = F - G
f:
	if s == 0 {
		goto z
	}
	goto q
A:
	s = 0
	goto f
e:
	s = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto f
C:
	r = 1
	H = E - r
	if H != 0 {
		p = p + r
		q = q + r
		E = H
		goto B
	}
	goto e
r:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ab != 95 {
		goto a
	}
	g = 9184112
	goto b
s:
	J = 8483915
	if b == J {
		goto D
	}
	t = b
	u = J
	K = 3
E:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[74]))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[74]))))
	if L == N {
		goto F
	}
	w = L - N
g:
	if w == 0 {
		g = 9175099
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = af
	goto t
D:
	w = 0
	goto g
G:
	w = 0
	goto g
F:
	v = 1
	O = K - v
	if O != 0 {
		t = t + v
		u = u + v
		K = O
		goto E
	}
	goto G
u:
	ag = *(*int32)(unsafe.Add(a, uint32(e+b-4)))
	if ag != 1952803932 {
		U = e
		goto x
	}
	g = 9175099
	goto b
v:
	P = 8535093
	if b == P {
		goto H
	}
	x = b
	y = P
	Q = 2
I:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[74]))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[74]))))
	if R == S {
		goto J
	}
	A = R - S
h:
	if A == 0 {
		goto y
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = aj
	goto w
H:
	A = 0
	goto h
K:
	A = 0
	goto h
J:
	z = 1
	T = Q - z
	if T != 0 {
		x = x + z
		y = y + z
		Q = T
		goto I
	}
	goto K
d:
	return
}
func Fn9865(m *base.Module, l0 int32) {
	a := m.M
	var t, c, b, k, u, f, g, h, v, i, j, w, x, l, y, n int32
	var d, z, o, p, q, A, B, C, r, D, s, e, E int32
	t = m.G0
	c = t - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, _consts[75]))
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
	j = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(i) < uint32(j) {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = j << 2
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l = Fn9491(m, x, j*112)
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
	z = *(*int32)(unsafe.Add(a, _consts[77]))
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
	A = Fn9866(m, 0, q, c+8, 0)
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
	E = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = E
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[76])) = h << 2
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	r = Fn9491(m, C, h*112)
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
	h = *(*int32)(unsafe.Add(a, _consts[76]))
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
func Fn10077(m *base.Module, l0 int32) {
	a := m.M
	var c, b, f, g, u, v, h, d, i, w, j, k, x, y, z, A int32
	var B, C, l, n, D, E, o, e, p, F, q, r, G, H, I, s int32
	var t, J int32
	c = m.G0
	b = c + -64
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if u == 1 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[78]))
	h = 9357320
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i != 0 {
		goto c
	}
	j = h
	k = h
d:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	A = *(*int32)(unsafe.Add(a, uint32(g)+104))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	l = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(c+-4))) = l
	*(*int32)(unsafe.Add(a, uint32(c+-12))) = C
	*(*int32)(unsafe.Add(a, uint32(c+-16))) = A
	if l == z {
		goto e
	}
	n = 8446306
f:
	*(*int32)(unsafe.Add(a, uint32(c+-8))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	Fn11878(m, v, 8908084, c+-32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
g:
	m.G0 = b - -64
	return
a:
	E = *(*int32)(unsafe.Add(a, _consts[78]))
	o = 9357320
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if p != 0 {
		goto h
	}
	q = o
	r = o
i:
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	s = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(c+-44))) = s
	if s == I {
		goto j
	}
	t = 8446306
k:
	*(*int32)(unsafe.Add(a, uint32(c+-48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn11878(m, E, 8908014, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto g
c:
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = w + 16
	k = 9159636
	goto d
e:
	n = 8401197
	goto f
b:
	return
h:
	F = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = F + 16
	r = 9159636
	goto i
j:
	t = 8401197
	goto k
}
func Fn10177(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, e, v, f, w, x, b, c, l, y, h, z, A, n, B, i int32
	var C, D, E, F, o, d, G, p, j, H, q, I, r, k, J, K int32
	var s, L, N, t, O, P, Q, R, g int32
	_ = P
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if w != 6 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if x != 6 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = l + n
	d = Fn9490(m, o&-8+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	p = d + 16
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j != 0 {
		goto g
	}
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = H + 1
	if q != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = E&F&512 | 22
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + I
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	k = r
d:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 262
	g = l1
b:
	return g + 28
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if J == 0 {
		goto k
	}
	s = f
l:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if L == 0 {
		goto m
	}
	t = e
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = Fn11677(m, l0+O, s, t)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = R
	goto b
e:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + y
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if z&64 == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = A + 1
		k = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 6
	g = l1
	goto b
f:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + B
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if C&64 == 0 {
		D = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
		k = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 6
	g = l1
	goto b
a:
	return 0
g:
	base.MemoryCopy(m, p, c+16, j)
	goto h
i:
	base.MemoryCopy(m, p+j, b+16, q)
	goto j
k:
	Fn10099(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = 25638056
	goto l
m:
	Fn10101(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	t = 25638056
	goto n
}
func Fn10215(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = Fn11691(m, c, k)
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
	Fn11804(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	G = *(*int32)(unsafe.Add(a, _consts[41]))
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
	J = 25493620
	K = *(*int32)(unsafe.Add(a, _consts[79]))
	q = K - 1
	*(*int32)(unsafe.Add(a, _consts[79])) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if q == 0 {
		goto n
	}
o:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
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
	Fn10105(m, i, l0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		c = 25638056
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
	Q = Fn10127(m, l0, u)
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
	N = 25493620
	O = *(*int32)(unsafe.Add(a, _consts[79]))
	s = O - 1
	*(*int32)(unsafe.Add(a, _consts[79])) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if s == 0 {
		goto r
	}
s:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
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
	*(*int32)(unsafe.Add(a, _consts[79])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
q:
	return l1 + 56
r:
	*(*int32)(unsafe.Add(a, _consts[79])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto s
}
func Fn10219(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = Fn11691(m, h, j)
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
	Fn11804(m, D)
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
	Fn11804(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	K = *(*int32)(unsafe.Add(a, _consts[41]))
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
	O = 25493620
	P = *(*int32)(unsafe.Add(a, _consts[79]))
	r = P - 1
	*(*int32)(unsafe.Add(a, _consts[79])) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if r == 0 {
		goto l
	}
m:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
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
	U = Fn10127(m, l0, v)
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
	R = 25493620
	S = *(*int32)(unsafe.Add(a, _consts[79]))
	t = S - 1
	*(*int32)(unsafe.Add(a, _consts[79])) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if t == 0 {
		goto p
	}
q:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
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
	*(*int32)(unsafe.Add(a, _consts[79])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
o:
	return l1 + 56
p:
	*(*int32)(unsafe.Add(a, _consts[79])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto q
}
func Fn10221(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = Fn11691(m, c, k)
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
	Fn11804(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	G = *(*int32)(unsafe.Add(a, _consts[41]))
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
	J = 25493620
	K = *(*int32)(unsafe.Add(a, _consts[79]))
	q = K - 1
	*(*int32)(unsafe.Add(a, _consts[79])) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if q == 0 {
		goto n
	}
o:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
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
	Fn10105(m, i, l0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		c = 25638056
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
	Q = Fn10127(m, l0, u)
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
	N = 25493620
	O = *(*int32)(unsafe.Add(a, _consts[79]))
	s = O - 1
	*(*int32)(unsafe.Add(a, _consts[79])) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if s == 0 {
		goto r
	}
s:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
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
	*(*int32)(unsafe.Add(a, _consts[79])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
q:
	return l1 + 56
r:
	*(*int32)(unsafe.Add(a, _consts[79])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto s
}
func Fn10235(m *base.Module, l0 int32, l1 int32) int32 {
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
	V = 25493620
	W = *(*int32)(unsafe.Add(a, _consts[79]))
	z = W - 1
	*(*int32)(unsafe.Add(a, _consts[79])) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if z == 0 {
		goto l
	}
m:
	X = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if X != 1 {
		B = A
		goto g
	}
	Y = Fn10127(m, l0, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return Y
b:
	T = Fn10224(m, l0, l1, c, b)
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
	Fn9443(m, R)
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
	N = Fn11716(m, d, e)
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
	*(*int32)(unsafe.Add(a, _consts[79])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
}
func Fn10236(m *base.Module, l0 int32, l1 int32) int32 {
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
	V = 25493620
	W = *(*int32)(unsafe.Add(a, _consts[79]))
	z = W - 1
	*(*int32)(unsafe.Add(a, _consts[79])) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if z == 0 {
		goto l
	}
m:
	X = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if X != 1 {
		B = A
		goto g
	}
	Y = Fn10127(m, l0, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return Y
g:
	return B
b:
	T = Fn10224(m, l0, l1, c, b)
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
	Fn9443(m, R)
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
	N = Fn11716(m, d, e)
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
	*(*int32)(unsafe.Add(a, _consts[79])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
}
func Fn10243(m *base.Module, l0 int32, l1 int32) int32 {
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
	U = 25493620
	V = *(*int32)(unsafe.Add(a, _consts[79]))
	z = V - 1
	*(*int32)(unsafe.Add(a, _consts[79])) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if z == 0 {
		goto l
	}
m:
	W = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if W != 1 {
		B = A
		goto g
	}
	X = Fn10127(m, l0, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return X
b:
	S = Fn10241(m, l0, l1, b, c)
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
	Fn9443(m, Q)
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
	L = Fn11716(m, d, e)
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
	*(*int32)(unsafe.Add(a, _consts[79])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
}
func Fn10245(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = Fn10241(m, l0, l1, c, b)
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
	Fn9443(m, Q)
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
	Fn9443(m, U)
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
	L = Fn11716(m, d, e)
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
func Fn10252(m *base.Module, l0 int32, l1 int32) int32 {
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
	V = 25493620
	W = *(*int32)(unsafe.Add(a, _consts[79]))
	z = W - 1
	*(*int32)(unsafe.Add(a, _consts[79])) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if z == 0 {
		goto l
	}
m:
	X = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if X != 1 {
		B = A
		goto g
	}
	Y = Fn10127(m, l0, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return Y
b:
	T = Fn10241(m, l0, l1, c, b)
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
	Fn9443(m, R)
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
	N = Fn11716(m, d, e)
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
	*(*int32)(unsafe.Add(a, _consts[79])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
}
func Fn10253(m *base.Module, l0 int32, l1 int32) int32 {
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
	V = 25493620
	W = *(*int32)(unsafe.Add(a, _consts[79]))
	z = W - 1
	*(*int32)(unsafe.Add(a, _consts[79])) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if z == 0 {
		goto l
	}
m:
	X = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if X != 1 {
		B = A
		goto g
	}
	Y = Fn10127(m, l0, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return Y
g:
	return B
b:
	T = Fn10241(m, l0, l1, c, b)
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
	Fn9443(m, R)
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
	N = Fn11716(m, d, e)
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
	*(*int32)(unsafe.Add(a, _consts[79])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
}
func Fn10280(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11215(m, e)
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
	Fn11804(m, W)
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
	F = Fn10107(m, b, g, 1, int32(uint32(E)>>31), d+12)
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
	Fn11804(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10337(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn11650(m, f)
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
	Fn11804(m, Z)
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
	Fn10105(m, j, l0)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		d = 25638056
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
	Fn9443(m, b)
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
func Fn10456(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn9465(m)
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
	Fn11872(m, 8, 8871703, q)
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
	Fn9486(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	c = l1
	goto a
}
func Fn10503(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, x, b, y, k, f, l, z, n, A, B, C, g, o, p, D int32
	var c, q, r, E, F, d, G, H, s, I, h, J, t, K, u, L int32
	var N, O, i, e, P, Q, R, v, S, T, w, U int32
	var V, W, X int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = j + x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = y - 1
	f = *(*int32)(unsafe.Add(a, uint32(j)+12))
	l = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(l) <= uint32(k) {
		goto d
	}
	n = k
e:
	A = *(*int32)(unsafe.Add(a, uint32(f)+28))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+n*20)+11)))
	if B&6 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + C
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if o == 12 {
		goto f
	}
	c = g
	q = o
g:
	if q&255 == 10 {
		goto h
	}
	d = Fn9465(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	V = *(*int64)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	s = d
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if J == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	u = K - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11804(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
a:
	return l1 + 28
c:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + O
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if P == 10 {
		goto j
	}
	X = *(*int64)(unsafe.Add(a, uint32(i)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	goto a
d:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if z&64 == 0 {
		goto c
	}
	n = l
	goto e
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	c = p
	q = D
	goto g
h:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	s = F
	goto i
b:
	return 0
j:
	W = *(*int64)(unsafe.Add(a, uint32(e)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	v = R - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v == 0 {
		goto k
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if T == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = U + 1
	goto a
k:
	Fn9486(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10626(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, v, b, o, p, q, w, x, h, r, y, z, f, A, s, B int32
	var d, i, c, C, D, j, E, F, G, e, H, I, g, J, K, L int32
	var N, O, k, t, l, P, Q, R, S, u, T, U int32
	var V int64
	n = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + o
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if q == n {
		goto e
	}
	h = p
	r = q
f:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r&255 == 6 {
		goto g
	}
	s = Fn11655(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	d = s
	i = s
h:
	c = l0 + z
	C = *(*int32)(unsafe.Add(a, uint32(f)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+36))
	j = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, i, 1, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if j == 0 {
		goto i
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if O != 15 {
		k = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
a:
	if d == 0 {
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if R&64 != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	u = S - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto c
	}
	Fn9443(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
c:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 16
	return U + 28
e:
	Fn10105(m, o, l0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
		h = 25638056
		r = x
		goto f
	}
b:
	return 0
g:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	d = n
	i = A
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	t = y & 3
	if t == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if P&33554431 == 0 {
		goto a
	}
	Fn10104(m, c, k, l, t)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto a
i:
	F = *(*int32)(unsafe.Add(a, uint32(f)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	e = m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, i, 1, b, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if c == e {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, _consts[41]))
	if N == 0 {
		k = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if I != 10 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if J != 1 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(e))) = V
	Fn9486(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10725(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn11655(m, h)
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
	Fn9443(m, d)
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
	Fn11804(m, R)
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
	I = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn9486(m, g)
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
func Fn10868(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10860(m, g, i, b, l1, l0)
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
	Fn9443(m, c)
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
	Fn10105(m, l, l0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		d = 25638056
		goto f
	}
a:
	return 0
i:
	h = Fn11650(m, d)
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
	Fn10322(m, e, d, l1, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
l:
	Fn10099(m, l0)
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
	Fn10434(m, f, r, l1, l0)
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
	Fn10434(m, f, 0, l1, l0)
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
func Fn10933(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11805(m, b+56)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn11805(m, b+72)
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
	Fn11804(m, J)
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
	t = Fn10932(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		return t
	}
a:
	return 0
f:
	Fn11872(m, 8, 8871852, 0)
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
func Fn11201(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, G, b, u, H, v, I, j, c, J, K, f, L, w, N, k int32
	var l, x, y, z, g, A, h, B, O, n, C, P, o, p, q, r int32
	var s, Q, R, S, T, d, U, V, W, X, Y, D, E, Z, aa, ab int32
	var F, ac, t, ad, ae int32
	var i int64
	e = 0
	G = m.G0
	b = G - 32
	m.G0 = b
	u = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != u {
		goto f
	}
	j = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[82]))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 8 {
		goto g
	}
	n = c
h:
	C = 1
	if n == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = 3
	p = j
	q = P + 16
	r = C
	s = 0
d:
	Fn9530(m, o, r, q, s, p)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	m.G0 = b + 32
	return
b:
	R = *(*int32)(unsafe.Add(a, _consts[83]))
	if R != 0 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if U == 2 {
		goto k
	}
l:
	W = *(*int32)(unsafe.Add(a, _consts[84]))
	Fn11878(m, W, 8935170, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto e
f:
	v = 1
	Fn9529(m, v, v)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		o = u
		p = e
		q = e
		r = e
		s = 0
		goto d
	}
a:
	return
g:
	if c == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	f = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if f == c {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if L&1 != 0 {
		goto m
	}
	z = f
n:
	g = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(g == c)
	if g == c {
		h = A
		goto c
	}
	if g != 0 {
		z = g
		goto n
	}
	h = A
c:
	B = h
o:
	if B != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[82]))
	n = O
	goto h
m:
	w = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if w == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+288))
	k = N
	l = w - 1
q:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	y = base.B2i32(x == c)
	if x == c {
		h = y
		goto c
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto q
	}
	h = y
	goto c
p:
	B = 0
	goto o
i:
	o = 9
	p = j
	q = e
	r = C
	s = 18
	goto d
j:
	S = *(*int32)(unsafe.Add(a, _consts[84]))
	Fn11878(m, S, 8434255, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto e
r:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+184))
	D = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(Y)+32)) = D
	E = *(*int32)(unsafe.Add(a, _consts[86]))
	if E != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, _consts[86])) = d
	Z = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = Z
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	if F&65280 != 0 {
		goto u
	}
v:
	Fn11196(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	V = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if V == 0 {
		goto r
	}
	goto l
s:
	*(*int32)(unsafe.Add(a, uint32(E)+180)) = D
	goto t
u:
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ad + 1
	goto v
}
func Fn11226(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, w, d, x, g, l, y, h, i, e, n, o, p, b, z, A int32
	var B, C, D, E, F, G, H, j, q, k, I, c, J, K, L, N int32
	var O, r, P, s, Q, t, u, R, S int32
	var f int64
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, _consts[88]))
	x = 1
	*(*uint8)(unsafe.Add(a, _consts[89])) = uint8(x)
	g = *(*int32)(unsafe.Add(a, _consts[90]))
	l = *(*int32)(unsafe.Add(a, _consts[91]))
	if g != l {
		goto e
	}
f:
	k = 0
	*(*uint8)(unsafe.Add(a, _consts[89])) = uint8(k)
	I = m.G0
	c = I - 32
	m.G0 = c
	J = *(*int32)(unsafe.Add(a, uint32(d)+184))
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = k
	K = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = K
	L = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = L
	N = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = k
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	Fn11196(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	S = m.G0
	m.G0 = S + 32
	return
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r == 26 {
		goto i
	}
	t = b
	u = r
j:
	if u&-1008 != 0 {
		goto b
	}
	Fn11215(m, t)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	goto g
e:
	y = *(*int32)(unsafe.Add(a, _consts[92]))
	h = g << 2
	i = g
	e = y
k:
	n = h + e
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = 3
	if o&p != p {
		j = e
		goto c
	}
	b = o & -4
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if z&1 != 0 {
		j = e
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = i
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A | 256
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 1
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	m.T0[D].(func(*base.Module, int32))(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = F - 1
	G = *(*int32)(unsafe.Add(a, _consts[88]))
	if G != d {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, _consts[92]))
	j = H
c:
	q = i + 1
	if l != q {
		h = h + 4
		i = q
		e = j
		goto k
	}
	goto f
a:
	return
i:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if P&2 == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = s
	u = Q
	goto j
	goto b
}
func Fn11276(m *base.Module, l0 int32) {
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
	G = Fn9490(m, j)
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
	Fn9443(m, A)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
c:
	E = Fn9441(m, j)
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
	Fn28045(m, A)
	a = m.M
	return
}
func Fn11302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aB = Fn11295(m, l0, 0)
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
	aI = Fn9490(m, Z)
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
	au = Fn11274(m, l0, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto i
z:
	Fn11272(m, l0)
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
	aG = Fn9441(m, Z)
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
func Fn11576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, u, b, f, v, h, w, x, y, e, z, A, B, i, j int32
	var k, C, l, D, E, F, n, G, H, o, p, c, I, d, J, q int32
	var K, L, N, g, r int32
	s = *(*int32)(unsafe.Add(a, _consts[93]))
	if s != 0 {
		goto b
	}
	b = 25639048
c:
	f = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v&536877136 | 278529
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 25639204
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	y = *(*int32)(unsafe.Add(a, _consts[94]))
	if y == -1 {
		goto d
	}
	e = 3
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if z == 2 {
		goto f
	}
	k = e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if C != 2 {
		goto h
	}
	l = l0 + 104
i:
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if E == 2 {
		goto j
	}
	n = 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if G == 2 {
		goto l
	}
	o = 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	p = l1 + 16
	c = Fn28022(m, p)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != I {
		goto n
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if L&64 != 0 {
		g = l1
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N + 1
	g = l1
a:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25642944
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	return b
b:
	t = Fn9498(m, 1, 156)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		b = t
		goto c
	}
o:
	return 0
d:
	e = f
	goto e
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	i = A + B
	if uint32(e) < uint32(i) {
		goto p
	}
	j = e
q:
	k = j
	goto g
p:
	j = i
	goto q
h:
	l = 25643204
	goto i
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	n = F
	goto k
l:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	o = H
	goto m
n:
	d = Fn9490(m, c&-8+24)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	q = d + 16
	if c != 0 {
		goto r
	}
s:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(c+q))) = uint8(K)
	g = d
	goto a
r:
	base.MemoryCopy(m, q, p, c)
	goto s
}
func Fn11713(m *base.Module, l0 int32) int32 {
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
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[95]))))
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
	d = Fn9490(m, c&-8+24)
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
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[95]))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(E)
	t = 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f+t))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[95]))))
	*(*uint8)(unsafe.Add(a, uint32(e+t))) = uint8(G)
	u = 2
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f+u))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[95]))))
	*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(I)
	v = 3
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f+v))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[95]))))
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
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[95]))))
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
func Fn11794(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[96])))
	if h == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[96]))) = L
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
	R = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[96]))) = l0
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
	Fn11874(m, 1, 8397417, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	e = Fn28044(m, int32(int64(int32(4)<<(uint(c)%32))+int64(int32(20))))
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
	Fn28045(m, l0)
	a = m.M
	return b
m:
	return 0
}
func Fn12147(m *base.Module, l0 int32) {
	a := m.M
	var J, b, K, p, L, q, N, r, O, P, Q, R, S, T, U, V int32
	var s, W, c, d, X, Y, Z, t, aa, u, ab, v, w, h, ac, ad int32
	var x, j, e, k, ae, y, af, f, l, z, ag, ah, ai, A, aj, B int32
	var ak, C, D, i, al, am, E, n, g, o, an, F, ao, ap int32
	var aq, ar, G, H, I int64
	J = m.G0
	b = J - 48
	m.G0 = b
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if K == 1 {
		goto l
	}
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(q)
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	Fn11805(m, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn11805(m, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(l0)))
	if G != 0 {
		goto m
	}
n:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(S)
e:
	m.G0 = b + 48
	return
l:
	p = 0
	Fn11878(m, p, 8585612, p)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto e
	}
a:
	return
o:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	Fn12123(m, b+8, G)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn12113(m, -2, b+8, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(s)
	if U == s {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if W != 7 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = 0
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if X&4 != 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = *(*int32)(unsafe.Add(a, uint32(u+(ab|d)<<2)))
	if v == -1 {
		j = d
		goto b
	}
	w = v
q:
	h = w + u
	ac = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ac != d {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ad != 0 {
		goto g
	}
	e = h
h:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	if y&65280 != 0 {
		goto r
	}
s:
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = 1
	z = 0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ag&4 != 0 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B+(ak|l)<<2)))
	if C == -1 {
		n = z
		goto c
	}
	D = C
u:
	i = D + B
	al = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if al != l {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if am != 0 {
		goto i
	}
	g = i
j:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = o
	if F&65280 == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ao + 1
d:
	Fn11805(m, b+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto e
m:
	R = *(*int32)(unsafe.Add(a, _consts[41]))
	if R == 0 {
		goto o
	}
	goto n
f:
	H = *(*int64)(unsafe.Add(a, uint32(l0)))
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	if H == I {
		goto d
	}
	m.Gophper.Obj_release(m, H)
	a = m.M
	goto d
b:
	e = j
	goto h
p:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(d) < uint32(Y) {
		goto v
	}
w:
	e = 0
	goto h
v:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = Z + 0
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if aa != 0 {
		j = t
		goto b
	}
	goto w
x:
	j = d
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if x != -1 {
		w = x
		goto q
	}
	goto x
r:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
	goto s
c:
	g = n
	goto j
t:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(l) < uint32(ah) {
		goto y
	}
z:
	g = 0
	goto j
y:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+16))
	A = ai + 16
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if aj != 0 {
		n = A
		goto c
	}
	goto z
k:
	n = z
	goto c
i:
	E = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if E != -1 {
		D = E
		goto u
	}
	goto k
	goto k
}
func Fn12397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn12506(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, Q, g, R, h, i, t, u, j, v, k, S, w, x, p int32
	var y, z, T, U, V, W, q, A, e, l, X, B, n, C, o, Y int32
	var D, E, r, F, Z, G, aa, H, b, ab, ac, ad, I, ae, af, s int32
	var J, K, L, ag, N, O, P, ah, f, ai, aj, ak, al int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		goto j
	}
	g = c
k:
	if l1 != 0 {
		goto l
	}
	h = c
m:
	if g == 0 {
		b = c
		goto b
	}
	if g == h {
		b = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == 0 {
		e = c
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 7 < uint32(t) {
		e = c
		goto c
	}
	if int32(1)<<(uint(t)%32)&166 == 0 {
		e = c
		goto c
	}
	u = -1
	if i == 0 {
		p = u
		goto f
	}
	j = g
n:
	if j == 0 {
		p = u
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if v != 0 {
		goto o
	}
p:
	x = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if x != 0 {
		j = x
		goto n
	}
	p = 0
f:
	y = p
q:
	if y == 0 {
		e = c
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto r
	}
	V = Fn12689(m, z)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	q = V
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	if q != 0 {
		goto t
	}
	A = -1
u:
	e = A
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l == 0 {
		b = e
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1 < uint32(X-3) {
		b = e
		goto b
	}
	B = -1
	if l == 0 {
		r = B
		goto g
	}
	n = g
v:
	if n == 0 {
		r = B
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if C != 0 {
		goto w
	}
x:
	E = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if E != 0 {
		n = E
		goto v
	}
	r = 0
g:
	F = r
y:
	if F == 0 {
		b = e
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	G = Fn12689(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = G
	if G != 0 {
		goto z
	}
	H = -1
A:
	b = H
b:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch ab - 2 {
	case 0:
		goto B
	default:
	case 3:
		goto C
	case 12:
		goto D
	case 15:
		goto E
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	return b
j:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+80))
	g = Q
	goto k
l:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	h = R
	goto m
o:
	k = v
F:
	if uint32(i) < uint32(k+20) {
		goto G
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if !(uint32(S) < uint32(i)) {
		y = 1
		goto q
	}
G:
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if w != 0 {
		k = w
		goto F
	}
	goto p
r:
	T = Fn12225(m, h, z, -1)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		q = T
		goto s
	}
d:
	return 0
t:
	A = 0
	goto u
w:
	o = C
H:
	if uint32(l) < uint32(o+20) {
		goto I
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if !(uint32(Y) < uint32(l)) {
		F = 1
		goto y
	}
I:
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if D != 0 {
		o = D
		goto H
	}
	goto x
z:
	H = e
	goto A
E:
	Fn12507(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	goto a
D:
	if d == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if l0 == aj {
		goto J
	}
K:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if ak != l0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	return b
C:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = I
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	if l1 == I {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ae == 0 {
		goto L
	}
M:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if J == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)+48))
	if K == 0 {
		goto h
	}
	L = Fn12297(m, K, s)
	a = m.M
	if L != 0 {
		f = L
		goto i
	}
h:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if ag == 1 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if N == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+48))
	if O == 0 {
		goto e
	}
	P = Fn12297(m, O, s)
	a = m.M
	if P != 0 {
		f = P
		goto i
	}
e:
	ah = Fn12234(m, s)
	a = m.M
	f = ah
i:
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	ai = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	return b
B:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ac == 0 {
		goto a
	}
	Fn12623(m, d, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	return b
L:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if af == 0 {
		goto a
	}
	goto M
J:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	goto K
}
func Fn12559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, G, c, H, r, I, s, J, t, K, L, u, N, O, P, Q int32
	var v, w, d, e, h, i, j, x, R, y, f, k, l, n, z, S int32
	var A, g, B, T, b, U, C, V, D, W, E, X, Y, F, Z, aa int32
	var ab, ac int32
	var o, p int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if q == 0 {
		goto h
	}
	w = q
i:
	d = w
d:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l2 != h {
		goto k
	}
l:
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if k == l1 {
		goto m
	}
	if k == 0 {
		goto n
	}
	if l1 == 0 {
		goto o
	}
	l = k
	n = l1
p:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if z != S {
		goto q
	}
	A = 1
	if z != 0 {
		l = l + A
		n = n + A
		goto p
	}
	g = 1
b:
	if g == 0 {
		d = e
		goto d
	}
	return e
h:
	G = *(*int32)(unsafe.Add(a, _consts[97]))
	c = m.T0[G].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c != 0 {
		goto r
	}
s:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = v
	return v
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	w = c
	goto i
a:
	return 0
r:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = o
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 18
	r = Fn12689(m, 8874834)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	if r != 0 {
		goto u
	}
v:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[N].(func(*base.Module, int32))(m, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	P = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[P].(func(*base.Module, int32))(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto s
u:
	s = Fn12689(m, 8709409)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	if s != 0 {
		goto t
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[K].(func(*base.Module, int32))(m, t)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto v
j:
	B = 0
	T = *(*int32)(unsafe.Add(a, _consts[97]))
	b = m.T0[T].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if b != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	return B
k:
	if h == l2 {
		goto y
	}
	if h == 0 {
		goto z
	}
	if l2 == 0 {
		goto A
	}
	i = h
	j = l2
B:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if x != R {
		goto C
	}
	y = 1
	if x != 0 {
		i = i + y
		j = j + y
		goto B
	}
	f = 1
c:
	if f == 0 {
		d = e
		goto d
	}
	goto l
y:
	f = 1
	goto c
z:
	f = 0
	goto c
A:
	f = 0
	goto c
C:
	f = 0
	goto c
m:
	g = 1
	goto b
n:
	g = 0
	goto b
o:
	g = 0
	goto b
q:
	g = 0
	goto b
w:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 18
	if l1 != 0 {
		goto D
	}
E:
	if l2 == 0 {
		goto F
	}
	D = Fn12689(m, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	if D != 0 {
		goto G
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[X].(func(*base.Module, int32))(m, E)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if F != 0 {
		goto H
	}
g:
	ab = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[ab].(func(*base.Module, int32))(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto x
D:
	C = Fn12689(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	if C == 0 {
		goto f
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	return b
G:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	return b
H:
	Z = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[Z].(func(*base.Module, int32))(m, F)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn12578(m *base.Module, l0 int32, l1 int32) {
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
func Fn12876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, p, c, q, b, r, h, s, t, u, v, j, i, l, w, g int32
	var x, y, n, z, A, k, B, C, o, D, E, F, G, H, I, J int32
	var d int32
	var e int64
	_ = B
	f = 0
	p = m.G0
	c = p - 224
	m.G0 = c
	if l0 == f {
		d = f
		goto b
	}
	if l1 == 0 {
		d = f
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[97]))
	b = m.T0[q].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	if l3 != 0 {
		goto d
	}
e:
	u = Fn12689(m, 9227881)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = u
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	B = Fn27984(m, c+16, 199, 8563629, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+215)) = uint8(o)
	D = Fn12689(m, c+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	F = Fn12873(m, l0, l1, l2, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F < 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = I + 1
	if l2 != 0 {
		d = l2
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = J
b:
	m.G0 = c + 224
	return d
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	h = 0
	Fn12269(m, h, h, h, 14, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = f
	goto b
h:
	j = Fn28022(m, l3)
	a = m.M
	i = Fn28022(m, 9227881)
	a = m.M
	l = j + i
	w = *(*int32)(unsafe.Add(a, _consts[97]))
	g = m.T0[w].(func(*base.Module, int32) int32)(m, l+2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 0 {
		goto i
	}
	if i != 0 {
		goto j
	}
k:
	n = g + i
	z = 124
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(z)
	if j != 0 {
		goto l
	}
m:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(g+l+1))) = uint8(A)
	k = g
	goto f
d:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if t != 0 {
		goto h
	}
	goto e
i:
	Fn12859(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = f
	goto b
j:
	base.MemoryCopy(m, g, int32(9227881), i)
	goto k
l:
	base.MemoryCopy(m, n+1, l3, j)
	goto m
g:
	Fn12859(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = o
	goto b
}
func Fn13636(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn15919(m, l1, 8985327, 674)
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
	r = Fn28014(m, e, q)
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
	H = Fn15925(m, e, b+4, b+12)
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
	Fn15908(m, e, 8985327, 719)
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
	D = Fn15925(m, f+1, b+4, b+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == 0 {
		d = c
		goto a
	}
	F = Fn15925(m, e, b+4, b+12)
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
func Fn13663(m *base.Module, l0 int32, l1 int32) {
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
func Fn13674(m *base.Module, l0 int32, l1 int64) {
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
	b = Fn16511(m)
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
	B = Fn15804(m, A, c)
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
	Fn13655(m, c)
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
	Fn16515(m, b)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto i
	}
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9134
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
	E = Fn16524(m, b, c)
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
	Fn13655(m, h)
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
func Fn14048(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, n, o, p, e, q, r, f, s, t, u, g, v, w, x, y int32
	var h, z, A, B, c, C, D, E, i, F, G, H, I, J, K, L int32
	var j, N, O, P, Q, R, d, S, T, k, U, V, W, X, Y, l int32
	var Z, aa int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n)+116))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+40)))
	if p&8 != 0 {
		goto f
	}
	if b == 0 {
		goto b
	}
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8988631, 793, 8971973)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
	Fn13998(m, l0, 50, 103, g, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 0
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if w == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+664))
	if B != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if c != 0 {
		goto h
	}
i:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8984646, 26, 8972004)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 20, 133, i, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = 0
d:
	if d == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = *(*int32)(unsafe.Add(a, uint32(V)+116))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+40)))
	if X&8 == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if Y != 256 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l)+268)))
	aa = Z + 1
	*(*uint16)(unsafe.Add(a, uint32(l)+268)) = uint16(aa)
e:
	return 3
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if base.B2i32(e == 256)&base.B2i32(b != 2) == 0 {
		goto k
	}
l:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8988631, 788, 8971973)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn13998(m, l0, 50, 103, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
k:
	if e == 256 {
		goto b
	}
	if b == 0 {
		goto b
	}
	goto l
a:
	return 0
g:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8988631, 800, 8971973)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 0
	Fn13998(m, l0, 10, 133, h, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
c:
	if A != 0 {
		goto m
	}
	j = 17
n:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N)+116))
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, l0, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = base.B2i32(Q != 0)
	goto d
o:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	*(*int32)(unsafe.Add(a, uint32(c)+716)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H)+116))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto c
	}
	d = 0
	goto d
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C != 0 {
		goto o
	}
	goto i
m:
	j = 33
	goto n
j:
	Fn15026(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15027(m, 8988631, 806, 8971973)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = 0
	Fn13998(m, l0, 80, 786691, k, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return 0
}
func Fn14377(m *base.Module, l0 int32, l1 int32) int32 {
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
	S = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[99]))))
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
	D = Fn14407(m)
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
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	Fn15027(m, 8976163, 151, 8688487)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	E = 0
	Fn15028(m, 3, 524550, E, E)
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
	Fn14406(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto a
n:
	Z = Fn14409(m, b, G)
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
	ac = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[100])))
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
func Fn15020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	t = Fn16111(m, 25698460, 9773)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[101]))
	if v == 0 {
		goto b
	}
	if l0 < 0 {
		goto g
	}
	h = l0 & -8388608
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	w = *(*int32)(unsafe.Add(a, _consts[102]))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.B2i32(x == 1) == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[103]))
	i = Fn15805(m, y, b - -64)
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
	A = Fn14337(m, b+320, 64, 9229957, b+48)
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
	r = Fn15021(m, l0)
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
	E = Fn14337(m, b - -64, 256, 9229945, b+32)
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
	G = Fn14337(m, l2, l3, 8561122, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn28022(m, l2)
	a = m.M
	if I != l3-1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	J = Fn14337(m, l2, l3, 8416922, b)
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
	f = Fn27826(m, e)
	a = m.M
	n = Fn28022(m, f)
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
func Fn15133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, v, e, w, x, k, y, z, A, B, l, C, n, D, E, f int32
	var F, G, H, I, g, J, h, o, K, c, L, p, q, N, O, i int32
	var P, Q, r, s, R, t, S, T, j, U, V, W, u, X, b int32
	d = 0
	v = m.G0
	e = v - 16
	m.G0 = e
	if l4 < d {
		goto d
	}
	if l2 != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15027(m, 8987827, 776, 8793358)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 6, 786690, u, u)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	b = d
b:
	m.G0 = e + 16
	return b
d:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8987827, 769, 8793358)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 6, 221, k, k)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		b = d
		goto b
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z != 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if G == 0 {
		goto h
	}
	h = 0
	if l0 == h {
		c = h
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		c = h
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = K
c:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(L)+56))
	if p != 0 {
		goto i
	}
j:
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8987827, 798, 8793358)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 6, 189, i, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	b = i
	goto b
f:
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8987827, 782, 8793358)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 6, 148, l, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = d
	goto b
g:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8987827, 787, 8793358)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 6, 131, f, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	b = f
	goto b
h:
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8987827, 791, 8793358)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 6, 131, g, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	b = g
	goto b
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if c != 1 {
		goto l
	}
	r = 0
m:
	s = m.T0[p].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, Q, l1, e+12, r+l4, l3, l4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if s == 0 {
		b = q
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t < 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	b = s
	goto b
i:
	q = 0
	if q < c {
		goto k
	}
	goto j
l:
	r = c
	goto m
n:
	Fn15026(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15027(m, 8987827, 807, 8793358)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 6, 189, j, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	b = j
	goto b
}
func Fn15434(m *base.Module, l0 int32, l1 int32) {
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
	Fn15424(m, b+256, b+320, 56)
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
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	au = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	T = base.I64_extend_i32_u(ag&q) + (S + au)
	*(*uint32)(unsafe.Add(a, uint32(r))) = uint32(T)
	z = r + 4
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105])))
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
	aj = *(*int32)(unsafe.Add(a, _consts[106]))
	Fn15427(m, b, aj, b+256)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	s = b + 384
	base.MemoryCopy(m, s, b, int32(256))
	k = b + 704
	Fn15411(m, k, s)
	a = m.M
	t = b + 640
	aw = Fn15419(m, t, k)
	a = m.M
	Fn15411(m, k, t)
	a = m.M
	Fn15409(m, t, k, s)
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
	Fn15409(m, P, b+576, g)
	a = m.M
	Fn15411(m, g, P)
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
	Fn15413(m, d+16)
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
	Fn28053(m, d, aN, 0, h)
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
	Fn15911(m, b+384, 256)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn15911(m, b, 256)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		m.G0 = b + 768
		return
	}
a:
	return
}
func Fn15550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, b, c, o, p, f, q, h, r, s, g, t, u, v, d, w int32
	var i, x, y, z, A, B, j, C, D, k, E, F, G, H, I, J int32
	var l, K, L, N, O, P, Q, R, e int32
	_, _, _ = x, z, L
	n = m.G0
	b = n - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h&2048 != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u != 128 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if v == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if w == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l1 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h | 2048
	z = Fn15030(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = B
i:
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	D = *(*int32)(unsafe.Add(a, uint32(d)+84))
	k = m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, C, l1, l2, j, l3, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if 0 < k {
		goto d
	}
	F = Fn15032(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto d
	}
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8979676, 482, 8677577)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i != 0 {
		goto j
	}
	l = 9357320
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	Fn15028(m, 6, 234, 8561386, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	L = Fn15033(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = k
c:
	m.G0 = b + 16
	return e
f:
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8979676, 459, 8677577)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 6, 134, f, f)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		e = f
		goto c
	}
a:
	return 0
g:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8979676, 464, 8677577)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 6, 188, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = g
	goto c
b:
	if l1 == 0 {
		goto e
	}
	O = Fn15547(m, l0, l3, l4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if 0 < O {
		goto e
	}
	e = 0
	goto c
h:
	x = Fn15030(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	goto i
j:
	l = i
	goto k
e:
	Q = Fn15549(m, l0, l1, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = Q
	goto c
}
func Fn15989(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ar, as, C, at, D, au, av, E, aw, ax, ay, az, aA, F, aB, G int32
	var e, f, g, aC, H, aD, h, c, I, J, K, i, L, N, j, k int32
	var O, P, l, n, Q, o, p, R, q, r, S, T, U, V, W, X int32
	var Y, Z, aE, s, aa, ab, t, ac, u, v, ad, w, x, ae, y, z int32
	var af, ag, A, aF, ah, ai, aj, d, B, b, ak, aG, al, aH, aI, am int32
	var aJ, aK, an, aL, aM, ao, aN, aO, aP, ap, aQ, aR, aS, aT, aq, aU int32
	if l0 == 0 {
		goto e
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D
	if l1 == D {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ax != 2 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.B2i32(ay != 0) == 0 {
		goto b
	}
	Fn15026(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn15027(m, 8978721, 1127, 9076058)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	F = 0
	Fn15028(m, 15, 129, F, F)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	return 0
e:
	Fn15026(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn15027(m, 8978721, 1118, 9076058)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	C = 0
	Fn15028(m, 15, 786690, C, C)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		return 0
	}
a:
	return 0
f:
	Fn15026(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn15027(m, 8978721, 1123, 9076058)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	E = 0
	Fn15028(m, 15, 786690, E, E)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	return 0
b:
	G = 1
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = f - G
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aC&4 != 0 {
		goto g
	}
	if f == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(aE+g<<2)))
	aa = 0
	ab = 16
	t = int32(uint32(s) >> (uint(ab) % 32))
	if t != 0 {
		goto i
	}
	ac = aa
j:
	if t != 0 {
		goto k
	}
	u = s
l:
	v = int32(uint32(u) >> 8)
	if v != 0 {
		goto m
	}
	ad = 0
n:
	if v != 0 {
		goto o
	}
	w = u
p:
	x = int32(uint32(w) >> 4)
	if x != 0 {
		goto q
	}
	ae = 0
r:
	if x != 0 {
		goto s
	}
	y = w
t:
	z = int32(uint32(y) >> 2)
	if z != 0 {
		goto u
	}
	af = 0
v:
	if z != 0 {
		goto w
	}
	ag = y
x:
	A = g<<5 | base.B2i32(s != aa) | ac | ad | ae | af + base.B2i32(1 < uint32(ag))
c:
	aF = base.I32_div_s(A+7, int32(8))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = 1
	aj = aF + base.B2i32(ah == ai)
	if uint32(aj) <= uint32(ai) {
		goto y
	}
	d = aj
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B == 0 {
		goto A
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(d) <= uint32(b) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	Fn15026(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn15027(m, 8978721, 1166, 9076058)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aq = 0
	Fn15028(m, 15, 116, aq, aq)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	return 0
g:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < H {
		goto C
	}
	Y = e
D:
	if f != 0 {
		goto E
	}
	Z = 0
F:
	A = Z
	goto c
C:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = aD
	c = g
	I = e
	J = H
	K = e
G:
	if c != 0 {
		goto H
	}
	i = -1
I:
	L = 0
	N = 16
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	k = int32(uint32(j) >> (uint(N) % 32))
	if k != 0 {
		goto J
	}
	O = L
K:
	P = 0
	if k != 0 {
		goto L
	}
	l = j
M:
	n = int32(uint32(l) >> 8)
	if n != 0 {
		goto N
	}
	Q = P
O:
	if n != 0 {
		goto P
	}
	o = l
Q:
	p = int32(uint32(o) >> 4)
	if p != 0 {
		goto R
	}
	R = 0
S:
	if p != 0 {
		goto T
	}
	q = o
U:
	r = int32(uint32(q) >> 2)
	if r != 0 {
		goto V
	}
	S = 0
W:
	if r != 0 {
		goto X
	}
	T = q
Y:
	if c != 0 {
		goto Z
	}
	U = O | base.B2i32(j != P) | Q | R | S + base.B2i32(1 < uint32(T))
aa:
	V = (i^-1)&32 + I + U
	W = 1
	X = J - W
	if X != 0 {
		h = h + 4
		c = c - W
		I = V
		J = X
		K = i
		goto G
	}
	Y = V
	goto D
H:
	i = K
	goto I
J:
	O = N
	goto K
L:
	l = k
	goto M
N:
	Q = 8
	goto O
P:
	o = n
	goto Q
R:
	R = 4
	goto S
T:
	q = p
	goto U
V:
	S = 2
	goto W
X:
	T = r
	goto Y
Z:
	U = L
	goto aa
E:
	Z = Y
	goto F
h:
	A = 0
	goto c
i:
	ac = ab
	goto j
k:
	u = t
	goto l
m:
	ad = 8
	goto n
o:
	w = v
	goto p
q:
	ae = 4
	goto r
s:
	y = x
	goto t
u:
	af = 2
	goto v
w:
	ag = z
	goto x
y:
	d = G
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	return 1
B:
	switch ah - 1 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
	Fn15026(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn15027(m, 8978721, 1159, 9076058)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ap = 0
	Fn15028(m, 15, 129, ap, ap)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	return 0
d:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aR
	return 1
ab:
	if b < 0 {
		goto ad
	}
	aK = Fn14419(m, l1, B, b, 1, 0)
	a = m.M
	an = aK
ae:
	if 0 <= an {
		goto d
	}
	Fn15026(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn15027(m, 8978721, 1154, 9076058)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ao = 0
	Fn15028(m, 15, 127, ao, ao)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	return 0
ac:
	if b < 0 {
		goto af
	}
	ak = 1
	aG = Fn14419(m, l1, B, b, ak, ak)
	a = m.M
	al = aG
ag:
	if 0 <= al {
		goto d
	}
	Fn15026(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn15027(m, 8978721, 1148, 9076058)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	am = 0
	Fn15028(m, 15, 127, am, am)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	return 0
af:
	al = -1
	goto ag
ad:
	an = -1
	goto ae
}
func Fn16699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, b, t, u, v, k, w, l, n, f, d, g, x, y, z, e int32
	var A, B, h, C, D, E, F, G, H, i, I, J, K, L, N, O int32
	var j, P, Q, R, S, o, p, q, T, r, U, V, c int32
	_, _, _, _, _ = t, D, J, Q, U
	s = m.G0
	b = s - 80
	m.G0 = b
	if l1 == 0 {
		c = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	t = Fn14335(m, l0, 9338688, b - -64)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch v {
	case 0:
		goto e
	case 1:
		goto f
	default:
		c = 0
	}
b:
	m.G0 = b + 80
	return c
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b))) = l2 + 2
	U = Fn14335(m, l0, 9306079, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = 1
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	l = w
h:
	if l <= 0 {
		c = 1
		goto b
	}
	n = l2 + 2
	f = 0
i:
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g == d {
		e = d
		goto c
	}
	if f < 0 {
		e = d
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if x <= f {
		e = d
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y+f<<2)))
	e = z
c:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	switch A {
	case 0:
		goto j
	case 1:
		goto k
	default:
		c = d
		goto b
	}
g:
	l = -1
	goto h
l:
	c = o
	goto b
d:
	o = 1
	p = f + o
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q == 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	r = T
n:
	if p < r {
		f = p
		goto i
	}
	goto l
k:
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	i = Fn16858(m, 0, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if i == 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	J = Fn14335(m, l0, 9226954, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15908(m, i, 8987377, 89)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	j = Fn16858(m, 0, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if j == 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	Q = Fn14335(m, l0, 9315432, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15908(m, j, 8987377, 93)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
j:
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = Fn16858(m, 0, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h == 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	D = Fn14335(m, l0, 9309694, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15908(m, h, 8987377, 83)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
m:
	r = -1
	goto n
}
func Fn16730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, n, b, o, i, d, f, p, q, g, r, s, t, c, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, j, k, X, l, e int32
	_, _, _, _, _, _, _, _, _ = v, y, A, C, E, I, L, R, T
	h = 0
	n = m.G0
	b = n - 96
	m.G0 = b
	if l1 == h {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = o
e:
	if i <= 0 {
		e = 1
		goto b
	}
	d = l3 + 4
	f = h
f:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l3
	p = Fn14335(m, l2, 9338425, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p <= 0 {
		goto g
	}
	g = 0
	if l1 == g {
		c = g
		goto c
	}
	if f < 0 {
		c = g
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r <= f {
		c = g
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s+f<<2)))
	c = t
c:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	C = Fn14335(m, l2, 9331247, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	E = Fn14335(m, l2, 9298042, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn14166(m, l2, c+4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G <= 0 {
		goto j
	}
	I = Fn14312(m, l2, 9356698)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if K != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	T = Fn14335(m, l2, 9331272, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
l:
	V = Fn14312(m, l2, 9356698)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V <= 0 {
		e = 0
		goto b
	}
	j = 1
	k = f + j
	if l1 == 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = X
n:
	if k < l {
		f = k
		goto f
	}
	e = j
b:
	m.G0 = b + 96
	return e
d:
	i = -1
	goto e
a:
	return 0
g:
	e = 0
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	v = Fn14335(m, l2, 9338561, b - -64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = Fn16876(m, l2, x, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn14312(m, l2, 9356698)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto i
j:
	e = 0
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	L = Fn14335(m, l2, 9299015, b+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	P = Fn16701(m, l2, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P <= 0 {
		goto o
	}
	R = Fn14312(m, l2, 9356698)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto l
o:
	e = 0
	goto b
m:
	l = -1
	goto n
}
func Fn16848(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, b, c, J, K, s, L, N, l, O, e, g, P, Q, R, d int32
	var t, S, f, h, n, T, o, U, u, v, V, w, i, p, W, q int32
	var X, x, y, Y, z, A, Z, B, aa, C, ab, ac, ad, r, ae, af int32
	var ag, ah, D, j, ai, aj, ak, al, am, E, an, F, ao, ap, G, aq int32
	var H, ar, as, k int32
	I = m.G0
	b = I - 32
	m.G0 = b
	c = Fn16511(m)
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
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15027(m, 8985218, 97, 9107954)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 34, 524303, l, l)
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
	n = 8443984
n:
	T = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	o = Fn15868(m, T)
	a = m.M
	U = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	u = Fn15868(m, U)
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
	A = 23563808
q:
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	D = Z
r:
	j = Fn14153(m, 2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	aj = Fn14099(m, j, D)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto d
	}
	al = Fn16524(m, c, j)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10686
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
	Fn16527(m, c, 10687)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn14151(m, H)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	k = 0
	goto b
w:
	Fn15026(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn15027(m, 8985218, 125, 9107954)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	G = 0
	Fn15028(m, 34, 524301, G, G)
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
	B = Fn28007(m, f, b+28, 10)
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
	Fn15026(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15027(m, 8985218, 116, 9107954)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 34, 143, r, r)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9156698
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(b))) = 9156747
	Fn15024(m, 4, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	H = r
	goto e
p:
	i = f
	p = 9189953
y:
	W = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	q = Fn15868(m, W)
	a = m.M
	X = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	x = Fn15868(m, X)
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
	A = 23563816
	goto q
d:
	goto w
s:
	F = -1
	goto t
}
func Fn16873(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, C, e, q, r, D, g, s, l, E, F, t, d, u, G, h int32
	var n, H, I, v, f, w, J, i, x, o, K, y, L, z, A, j int32
	var N, k, B, p, O, c int32
	b = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	e = l1
	q = b
	r = C
f:
	if base.B2i32(uint32(base.I32_extend8_s(r)-48) < 10) == 0 {
		c = b
		goto a
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	g = D + q*10 - 48
	if 255 < uint32(g) {
		c = b
		goto a
	}
	s = e + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if l == 0 {
		goto b
	}
	if l == 46 {
		goto b
	}
	if g != 0 {
		e = s
		q = g
		r = l
		goto f
	}
	c = b
a:
	return c
g:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if E != 46 {
		c = b
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	t = 0
	d = e + 4
	u = F
h:
	if base.B2i32(uint32(base.I32_extend8_s(u)-48) < 10) == 0 {
		c = b
		goto a
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(d-2))))
	h = G + t*10 - 48
	if 255 < uint32(h) {
		c = b
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d-1))))
	if n == 0 {
		goto c
	}
	if n == 46 {
		goto c
	}
	if h != 0 {
		t = h
		d = d + 1
		u = n
		goto h
	}
	c = b
	goto a
b:
	goto g
i:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(h)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d-1))))
	if H != 46 {
		c = b
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	v = 0
	f = d
	w = I
j:
	if base.B2i32(uint32(base.I32_extend8_s(w)-48) < 10) == 0 {
		c = b
		goto a
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	i = J + v*10 - 48
	if 255 < uint32(i) {
		c = b
		goto a
	}
	x = f + 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if o == 0 {
		goto d
	}
	if o == 46 {
		goto d
	}
	if i != 0 {
		v = i
		f = x
		w = o
		goto j
	}
	c = b
	goto a
c:
	goto i
k:
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(i)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if K != 46 {
		c = b
		goto a
	}
	y = f + 2
	L = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	z = 0
	A = L
	j = y
l:
	if base.B2i32(uint32(base.I32_extend8_s(A)-48) < 10) == 0 {
		c = b
		goto a
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	k = N + z*10 - 48
	if 255 < uint32(k) {
		c = b
		goto a
	}
	B = j + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if p == 0 {
		goto e
	}
	if p == 46 {
		goto e
	}
	if k != 0 {
		z = k
		A = p
		j = B
		goto l
	}
	c = b
	goto a
d:
	goto k
m:
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(k)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	c = base.B2i32(O == 0)
	goto a
e:
	goto m
}
func Fn17603(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, i, t, u, v, w, x, j, y, z, A, B, k, C, l int32
	var D, E, F, G, d, H, n, I, J, K, L, e, N, o, p, O int32
	var P, q, Q, r, R, S, f, T, U, V, g, W, X, Y, h, Z int32
	var c int32
	s = m.G0
	b = s - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != 0 {
		goto e
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l == 0 {
		goto c
	}
	D = Fn15979(m, l, l0+84)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8980702, 634, 8529524)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 57, 103, d, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = d
b:
	m.G0 = b + 16
	return c
i:
	Fn15026(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15027(m, 8980702, 626, 8529524)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 103, h, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = h
	goto b
j:
	Fn15026(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15027(m, 8980702, 616, 8529524)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 57, 103, g, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = g
	goto b
e:
	t = Fn15979(m, i, b+12)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto j
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = v&254 | base.B2i32(w != 0)
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(x)
	goto f
a:
	return 0
g:
	y = Fn15979(m, j, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto i
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B != 0 {
		goto k
	}
	k = 0
l:
	C = A&127 | k
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(C)
	goto h
k:
	k = -128
	goto l
c:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n == 0 {
		goto d
	}
	I = Fn15979(m, n, l0+96)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto d
	}
	Fn15026(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15027(m, 8980702, 641, 8529524)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 103, e, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = e
	goto b
d:
	o = 1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p == 0 {
		c = o
		goto b
	}
	O = Fn15979(m, p, b+4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto m
	}
	r = 650
n:
	Fn15026(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15027(m, 8980702, r, 8529524)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 103, f, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = f
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = q
	c = o
	goto b
m:
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(q) <= uint32(Q-1) {
		goto o
	}
	r = 654
	goto n
}
func Fn17726(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn18773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, e, q, f, r, s, t, u, v, i, w, x, y, z, j, A int32
	var g, d, B, C, D, E, c, F, k, G, H, I, l, J, K, L int32
	var N, h, O, P, n, Q, R, S, T, U, V, W, X, o, Y, b int32
	p = m.G0
	e = p - 32
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 1 {
		goto c
	}
	Fn15026(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15027(m, 8981544, 675, 8790550)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 57, 125, o, o)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	b = -2
b:
	m.G0 = e + 32
	return b
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l1 == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if uint32(s) < uint32(t) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if x != l4 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = e + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8991905
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+76))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = Fn15438(m, B, D, 1, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
h:
	l = 0
	Fn15439(m, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	b = l
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	b = 1
	goto b
e:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8981544, 622, 8631598)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 142, 8712320, i)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		b = i
		goto b
	}
a:
	return 0
f:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8981544, 626, 8631598)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 158, 8410303, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = j
	goto b
i:
	if g != 0 {
		goto j
	}
k:
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15027(m, 8981544, 153, 8406643)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 220, h, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15439(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	b = h
	goto b
g:
	k = 0
	G = Fn15443(m, c, e+12, k, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if 0 < G {
		goto i
	}
	Fn15439(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto h
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = Fn18771(m, l0, l1, n, c, n, Q, l3, g+9)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = U
	Fn15439(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	b = 1
	goto b
j:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if K&1 != 0 {
		goto l
	}
	goto k
m:
	Fn15439(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	b = 0
	goto b
}
func Fn18998(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = Fn15993(m, f, z, y, c+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto n
	}
d:
	Fn15026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15027(m, 8977372, 713, 8530952)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 57, 154, p, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15911(m, x, 64)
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
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8965972, s, 8614816)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	Fn15028(m, 57, 252, 8909657, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = 0
	goto b
j:
	D = Fn28015(m, 8934674, i+1)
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
	C = Fn28015(m, 8549721, i+1)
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
	Fn15908(m, I, 8977372, 699)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = Fn15919(m, K, 8977372, 700)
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
func Fn19083(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn17966(m, u, v, l1)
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
	c = Fn17961(m, b)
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
	V = Fn17964(m, c, e, 0, Q, e+S<<(uint(p)%32), d, b+U*3, J)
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
	Fn17962(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = b
	goto i
d:
	Fn17962(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn17967(m, b)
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
	Fn15911(m, b, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	q = k
	goto j
e:
	A = Fn16356(m, l, b, h, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A <= 0 {
		goto b
	}
	C = Fn16360(m, l, i, g, 0)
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
func Fn19232(m *base.Module, l0 int32) int32 {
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
func Fn19869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	r = Fn19870(m, l0, l3)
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
	d = Fn15082(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	J = Fn15089(m, d, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		c = b
		goto b
	}
	L = Fn15090(m, d, E, D)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		c = b
		goto b
	}
	O = Fn15090(m, d, C, B)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		c = b
		goto b
	}
	Q = Fn15092(m, d, e, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		c = b
		goto b
	}
	h = Fn15178(m, g)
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
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8990345, 82, 8778677)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 57, 202, l, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = b
b:
	Fn15911(m, e, 64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15083(m, d)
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
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8990345, 214, 8779052)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 130, i, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = b
	goto c
f:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8990345, 219, 8779052)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 131, j, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = b
	goto c
g:
	Fn15026(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15027(m, 8990345, 69, 8778677)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 57, 524294, k, k)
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
	W = Fn15089(m, d, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		c = b
		goto b
	}
	Y = Fn15090(m, d, e, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		c = b
		goto b
	}
	aa = Fn15092(m, d, e, 0)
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
func Fn19925(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, d, b, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, e, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q int32
	_, _, _, _ = s, u, K, N
	if l1 != 0 {
		goto f
	}
g:
	return
f:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < f {
		goto h
	}
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(z) <= uint32(l1) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(A) <= uint32(l1) {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(C) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l1
	return
h:
	c = l1 + 4
	d = 0
k:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto b
	}
	if l0 == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(g) <= uint32(b) {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(h) <= uint32(b) {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(j) {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
b:
	e = d + 1
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e < y {
		c = c + 4
		d = e
		goto k
	}
	goto i
d:
	o = *(*int32)(unsafe.Add(a, _consts[107]))
	if o != 0 {
		goto m
	}
n:
	w = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[w].(func(*base.Module, int32))(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if l == 0 {
		goto d
	}
	Fn19923(m, l0, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
l:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto b
a:
	return
m:
	p = *(*int32)(unsafe.Add(a, _consts[109]))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 25704416
	t = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = t - q
	u = 25704452
	v = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = v - 1
	goto n
c:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if E != 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, _consts[107]))
	if G != 0 {
		goto p
	}
q:
	P = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[P].(func(*base.Module, int32))(m, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto g
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	return
o:
	Fn19923(m, l0, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
p:
	H = *(*int32)(unsafe.Add(a, _consts[109]))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 25704416
	L = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = L - I
	N = 25704452
	O = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = O - 1
	goto q
}
func Fn20123(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	x = Fn19944(m, b, c, l)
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
	Fn19984(m, l0, 8566446, e)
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
	r = Fn19943(m, b, l)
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
	G = *(*int32)(unsafe.Add(a, _consts[107]))
	if G != 0 {
		goto m
	}
n:
	P = *(*int32)(unsafe.Add(a, _consts[108]))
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
	Fn19923(m, b, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
m:
	H = *(*int32)(unsafe.Add(a, _consts[109]))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 25704416
	L = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = L - I
	N = 25704452
	O = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = O - 1
	goto n
}
func Fn20633(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn20634(m, q, g+r, r)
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
	t = Fn20635(m, l0, l1, B-1)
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
	E = Fn28022(m, o)
	a = m.M
	f = E & 1073741823
	if f == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn19943(m, F, base.I64_extend_i32_u(f+53))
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
	z = Fn20153(m, l0, c)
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
func Fn20634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn19943(m, l0, base.I64_extend_i32_u(i+20))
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
	Fn19984(m, s, 8397351, 0)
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
	Fn19984(m, l, 8397351, 0)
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
func Fn20731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, o, p, q, b, e, f, r, s, g, j, t, u, v, k, w int32
	var x, y, h, z, A, B, C, c, d, l, D, E, F, i, G int32
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto f
	}
	p = Fn20718(m, l0, l1, l2, l3)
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
	D = Fn20718(m, l0, l, l2, l3)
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
	A = Fn20731(m, l0, z, l2, l3, h)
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
	u = Fn20731(m, l0, t, l2, l3, g)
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
	x = Fn20731(m, l0, w, l2, l3, k)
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
func Fn20763(m *base.Module, l0 int32) int32 {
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
	aF = Fn20481(m, aE, 0)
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
	O = Fn20638(m, h)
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
	aK = Fn20763(m, aJ)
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
func Fn20814(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, l, E, s, t, F, u, G, H, I, J, v, K, L, f, n int32
	var o, b, N, g, O, w, p, x, q, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, y, af, r, ag, ah, c, z int32
	var h, i, d, j, ai, A, B, aj, k, C, ak, al, D int32
	if l1 != 0 {
		goto m
	}
n:
	return
m:
	e = 0
o:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l == 176 {
		goto p
	}
	s = l
q:
	t = s & 255
	if t != 177 {
		goto r
	}
	u = l0
s:
	G = *(*int32)(unsafe.Add(a, uint32(u)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H < 2 {
		f = l0
		goto g
	}
	if l != 139 {
		goto t
	}
u:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = J
v:
	K = *(*int32)(unsafe.Add(a, uint32(v)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K+e<<4)+8))
	f = L
g:
	n = l2 + e
	o = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	b = f
a:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	g = N
w:
	switch g - 139 {
	case 0:
		goto x
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto c
	case 29:
		goto y
	case 31:
		goto z
	case 33:
		goto A
	case 38:
		goto h
	case 39:
		goto B
	default:
	}
	if g == 36 {
		goto C
	}
c:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(b)+5)))
	if ad&1056 != 0 {
		goto D
	}
	if g == 176 {
		goto E
	}
F:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	r = af
i:
	c = base.I32_extend8_s(r)
j:
	if o < 65 {
		goto k
	}
	if c < 65 {
		goto k
	}
	if 66 < uint32(o) {
		goto d
	}
	if 66 < uint32(c) {
		goto d
	}
e:
	al = 65
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(al)
b:
	D = e + 1
	if D != l1 {
		e = D
		goto o
	}
	goto n
p:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	s = E
	goto q
r:
	if t != 139 {
		f = l0
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = F
	goto s
t:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if I != 139 {
		v = l0
		goto v
	}
	goto u
C:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = Fn20481(m, ag, 0)
	a = m.M
	c = base.I32_extend8_s(ah)
	goto j
h:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	b = ac
	goto a
A:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aa != 88 {
		goto c
	}
	goto h
B:
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = *(*int32)(unsafe.Add(a, uint32(V)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y<<4+8)))
	b = Z
	goto a
x:
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = *(*int32)(unsafe.Add(a, uint32(S)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T+8)))
	b = U
	goto a
l:
	x = 68
	q = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	if q < 0 {
		r = x
		goto i
	}
	P = int32(*(*int16)(unsafe.Add(a, uint32(p)+34)))
	if P <= q {
		r = x
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+q*12)+5)))
	c = base.I32_extend8_s(R)
	goto j
z:
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if w == 0 {
		goto c
	}
	p = w
	goto l
y:
	O = *(*int32)(unsafe.Add(a, uint32(b)+44))
	p = O
	goto l
D:
	ae = *(*int32)(unsafe.Add(a, uint32(b+12)))
	b = ae
	goto a
E:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if y != 176 {
		g = y
		goto w
	}
	goto F
d:
	h = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if h == 65 {
		goto e
	}
	i = 0
	d = f
G:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 2 <= uint32(j-173) {
		goto H
	}
	if j == 174 {
		goto I
	}
	C = i
J:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = C
	d = ak
	goto G
k:
	if c < 65 {
		goto K
	}
	z = c
L:
	if z&-65 == 1 {
		goto e
	}
	goto d
K:
	z = o
	goto L
H:
	if j == 176 {
		goto M
	}
	A = j
N:
	B = A & 255
	switch B - 154 {
	case 0, 2:
		goto O
	case 1:
		goto P
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto b
	case 14:
		goto Q
	default:
	}
	if B != 118 {
		goto b
	}
	k = base.B2i32(i == 0) & base.B2i32(h == 66)
f:
	if k == 0 {
		goto b
	}
	goto e
Q:
	if h < 67 {
		goto b
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(d)+32)))
	k = int32(uint32(aj) >> 15)
	goto f
P:
	k = i ^ 1
	goto f
O:
	k = base.B2i32(66 < h)
	goto f
M:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	A = ai
	goto N
I:
	C = 1
	goto J
}
func Fn20874(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, q, r, d, e, s int64
	var b, c, t, u, v, o, g, w, x, y, z, p, A, B, C, i int32
	var D, E, F, k, G, H, I, J, h, K, L, N, O int32
	var l, P, Q, f, j float64
	_, _ = z, B
	n = 0
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c&63)+uint32(_consts[112]))))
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
	Q = Fn19936(m, b)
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
	z = Fn20109(m, w, g+8, x, y)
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
	B = Fn19988(m, A, 8424199, -1, p, -1)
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
	Fn19987(m, i, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
o:
	Fn19989(m, k)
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
	Fn19989(m, h)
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
func Fn20878(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, n, B, c, f, C, D, o, E, F, G, b, p, H, I, J int32
	var d, K, L, e, q, g, r, s, t, N, j, O, u, P, k, Q int32
	var l, v, w, h, x, y, R, S, i, T, U int32
	var z, V int64
	_ = I
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = Fn20050(m, A)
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
	d = Fn19930(m, z|1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
	Fn20064(m, l0)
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
	F = Fn20054(m, c, 1)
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
	I = Fn19988(m, p, 8766842, -1, 1, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
c:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(T)
	Fn20071(m, l0, d, base.I64_extend_i32_s(i-d), 14052, 16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return
e:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(y&15)+uint32(_consts[113]))))
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>4))+uint32(_consts[113]))))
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
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s&t)+uint32(_consts[113]))))
	*(*uint8)(unsafe.Add(a, uint32(e+r))) = uint8(N)
	j = 4
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(j)%32)))+uint32(_consts[113]))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(O)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g+r))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u&t)+uint32(_consts[113]))))
	*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(P)
	k = 2
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(j)%32)))+uint32(_consts[113]))))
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
func Fn21089(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, c, q, d, g, e, r, f, s, h, i, j, t, E, F, u int32
	var v, w, G, k, H, b, x, I, J, K, y, L, z, l, N, A int32
	var O, P, B, Q, R, C, n, S, o, p int32
	D = m.G0
	c = D - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if g == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+44))
	if r == 0 {
		k = e
		goto a
	}
	f = r
i:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if s == 0 {
		goto f
	}
	h = s
	i = e
j:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if j == t {
		goto k
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[114]))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[114]))))
	if E != F {
		goto f
	}
l:
	u = 1
	h = h + u
	i = i + u
	goto j
b:
	m.G0 = c + 16
	return p
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = 0
	p = o
	goto b
g:
	x = l0 + 76
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if I != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = b + 12
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = K
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d != 0 {
		goto o
	}
	z = 0
p:
	l = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, L, z, g-base.B2i32(g != 0), x)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	switch l {
	case 0:
		goto q
	default:
	case 7:
		o = l
		goto c
	}
	Fn21098(m, l0, 8584195, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	o = l
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	Fn21098(m, l0, 8572068, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	o = 1
	goto c
e:
	w = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if w != 0 {
		b = w
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	k = G
	goto a
r:
	k = e
	goto a
f:
	v = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if v != 0 {
		f = v
		goto i
	}
	goto r
k:
	if j != 0 {
		goto l
	}
	b = f
	goto g
d:
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = b + 24
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	y = J
	goto n
q:
	A = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if O != 0 {
		p = A
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if P != 14184 {
		n = 0
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(x)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if Q != 0 {
		n = 0
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if R != 0 {
		goto s
	}
	C = 66
t:
	n = C
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = n
	p = A
	goto b
o:
	z = d + 4
	goto p
s:
	C = 65
	goto t
}
func Fn21124(m *base.Module, l0 int32) int64 {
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
	S = Fn19972(m, t)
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
	u = Fn19982(m, b)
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
	ab = Fn19983(m, k, u)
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
	e = Fn19948(m, 8669413, h)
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
	F = *(*int32)(unsafe.Add(a, _consts[107]))
	if F != 0 {
		goto o
	}
p:
	O = *(*int32)(unsafe.Add(a, _consts[108]))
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
	r = Fn19971(m, D, e, -1, 133, q, i, q)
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
	G = *(*int32)(unsafe.Add(a, _consts[109]))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 25704416
	K = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = K - H
	L = 25704452
	N = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = N - 1
	goto p
h:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	v = Fn19973(m, U, 0)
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
	Fn19981(m, k, b)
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
func Fn21126(m *base.Module, l0 int32) {
	a := m.M
	var i, f, g, j int64
	var b, k, l, h, c, n, o, p, q, r, s, t, u, v, w, d int32
	var x, y, z, A, B, C, D, E, F, G, e, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	_, _, _, _, _, _, _, _ = r, t, B, D, L, O, W, Y
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	i = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if 0 < i {
		goto d
	}
e:
	h = l0 + 20
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if d != 0 {
		goto h
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		goto j
	}
k:
	S = *(*int32)(unsafe.Add(a, _consts[107]))
	if S != 0 {
		goto l
	}
m:
	aa = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[aa].(func(*base.Module, int32))(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
d:
	b = l0 + 56
	f = 0
n:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn21127(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = f + 1
	j = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if g < j {
		b = b + 4
		f = g
		goto n
	}
	goto e
a:
	return
f:
	n = *(*int32)(unsafe.Add(a, _consts[107]))
	if n != 0 {
		goto o
	}
p:
	v = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[v].(func(*base.Module, int32))(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto g
o:
	o = *(*int32)(unsafe.Add(a, _consts[109]))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 25704416
	s = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = s - p
	t = 25704452
	u = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = u - 1
	goto p
h:
	x = *(*int32)(unsafe.Add(a, _consts[107]))
	if x != 0 {
		goto q
	}
r:
	F = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[F].(func(*base.Module, int32))(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto i
q:
	y = *(*int32)(unsafe.Add(a, _consts[109]))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 25704416
	C = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = C - z
	D = 25704452
	E = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = E - 1
	goto r
j:
	H = *(*int32)(unsafe.Add(a, _consts[107]))
	if H != 0 {
		goto s
	}
t:
	Q = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[Q].(func(*base.Module, int32))(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto k
s:
	I = *(*int32)(unsafe.Add(a, _consts[109]))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 25704416
	N = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = N - J
	O = 25704452
	P = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = P - 1
	goto t
l:
	T = *(*int32)(unsafe.Add(a, _consts[109]))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 25704416
	X = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = X - U
	Y = 25704452
	Z = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = Z - 1
	goto m
}
func Fn21630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn28017(m, i, 9159633)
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
	F = 9357320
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
	am = 8656443
	an = Fn28022(m, am)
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
	bb = Fn21756(m, a9, ba)
	a = m.M
	at = bb
K:
	if at == 0 {
		goto a
	}
L:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	au = Fn21580(m, l2, bc, bd, F, G)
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
	aD = Fn28022(m, k)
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
	Q = 8439475
	R = Fn28022(m, Q)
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
	aN = Fn21954(m, aM, Q, R)
	a = m.M
	S = base.B2i32(aN != 0)
	goto Q
x:
	U = b + 8
	V = 8816243
	W = Fn28022(m, V)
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
	aQ = Fn21954(m, aP, V, W)
	a = m.M
	X = base.B2i32(aQ != 0)
	goto S
z:
	Z = b + 8
	aa = 8816243
	ab = Fn28022(m, aa)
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
	aU = Fn21954(m, aT, aa, ab)
	a = m.M
	ac = base.B2i32(aU != 0)
	goto U
B:
	ad = b + 8
	ae = 8738228
	af = Fn28022(m, ae)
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
	aY = Fn21954(m, aX, ae, af)
	a = m.M
	ag = base.B2i32(aY != 0)
	goto W
D:
	ah = b + 8
	ai = 8764088
	aj = Fn28022(m, ai)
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
	a1 = Fn21954(m, a0, ai, aj)
	a = m.M
	ak = base.B2i32(a1 != 0)
	goto Y
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(al)))
	a4 = Fn21954(m, a3, am, an)
	a = m.M
	ao = base.B2i32(a4 != 0)
	goto G
H:
	ap = b + 8
	aq = 8843329
	ar = Fn28022(m, aq)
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
	a7 = Fn21954(m, a6, aq, ar)
	a = m.M
	as = base.B2i32(a7 != 0)
	goto aa
J:
	at = 1
	goto K
M:
	return 0
}
func Fn22602(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 15228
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
	r = 15230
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
	c = 15228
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
	r = 15229
	goto j
}
func Fn22613(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 15239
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
	r = 15241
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
	c = 15239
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
	r = 15240
	goto j
}
func Fn22617(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 15250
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
	r = 15252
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
	c = 15250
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
	r = 15251
	goto j
}
func Fn22804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, c, e, q, f, J, K, L, N, O, P, g, h, i, r, Q int32
	var R, d, j, k, s, l, n, S, b, T, U, V, W, X, Y, Z int32
	var aa, ab, t, u, v, w, x, y, z, A, o, B, C, D, E, F int32
	var G, H, I int32
	p = 0
	if l3 <= p {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	e = *(*int32)(unsafe.Add(a, uint32(c)+52))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if q != 0 {
		goto b
	}
	x = l3 & 7
	if 8 <= uint32(l3) {
		goto c
	}
	C = e
d:
	D = x
	E = C
e:
	F = 1
	G = (E + F) & 15
	H = D - F
	if H != 0 {
		D = H
		E = G
		goto e
	}
	I = G
f:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = I
a:
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+28))
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(c)+64))
	O = *(*int32)(unsafe.Add(a, uint32(c)+60))
	P = *(*int32)(unsafe.Add(a, uint32(c)+56))
	g = e
	h = p
g:
	i = g << 6
	r = h << 2
	Q = *(*int32)(unsafe.Add(a, uint32(l2+r)))
	R = *(*int32)(unsafe.Add(a, uint32(r+l1)))
	d = R
	j = Q
	k = 0
	s = q
h:
	l = 2
	n = k << (uint(l) % 32)
	S = *(*int32)(unsafe.Add(a, uint32(i+O+n)))
	b = 1
	T = int32(*(*int16)(unsafe.Add(a, uint32(d+l))))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(K+S<<(uint(b)%32)+T<<(uint(b)%32)))))
	V = *(*int32)(unsafe.Add(a, uint32(n+(i+P))))
	W = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(L+V<<(uint(b)%32)+W<<(uint(b)%32)))))
	Y = *(*int32)(unsafe.Add(a, uint32(n+(N+i))))
	Z = int32(*(*int16)(unsafe.Add(a, uint32(d+4))))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(J+Y<<(uint(b)%32)+Z<<(uint(b)%32)))))
	ab = U + X + aa
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ab)
	t = s - b
	if t != 0 {
		d = d + 6
		j = j + l
		k = (k + b) & 15
		s = t
		goto h
	}
	u = 1
	v = (g + u) & 15
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = v
	w = h + u
	if w != l3 {
		g = v
		h = w
		goto g
	}
	goto a
c:
	y = e & 15
	z = l3 & 2147483640
i:
	A = 8
	o = y ^ A
	B = z - A
	if B != 0 {
		y = o
		z = B
		goto i
	}
	if x == 0 {
		I = o
		goto f
	}
	C = o
	goto d
}
func Fn23142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 23951088
	p = b + 220
	c = Fn24057(m, b+8)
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
	d = Fn24050(m, B+8, E, 0, p)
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
	Fn24054(m, h, l1, q, c, p)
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
	T = Fn26714(m, c+136)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn26714(m, c+72)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn23597(m, c)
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
	Fn24061(m, c, l2, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23394(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn24990(m, 8, 15964)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = Fn22960(m, 25705592, l0, l1)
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
	Z = *(*float64)(unsafe.Add(a, _consts[115]))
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
	Fn22958(m, b)
	a = m.M
	aa = *(*float64)(unsafe.Add(a, uint32(b)+32))
	ab = *(*float64)(unsafe.Add(a, uint32(b)+16))
	A = base.F64_sub(aa, ab)
	B = float64(180)
	k = *(*float64)(unsafe.Add(a, _consts[116]))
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
	Fn22958(m, b)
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
	Fn22961(m, 25705592, l0, w, l1)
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
	Fn22958(m, b)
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
func Fn23536(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn25472(m, 24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if w == 0 {
		goto g
	}
	g = Fn27063(m, w, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < R {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 15819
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
	b = Fn25472(m, 116)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b))) = 24330032
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	*(*int32)(unsafe.Add(a, uint32(b))) = 23907980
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
	V = Fn26703(m, f, 0, d+12, u)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	m.G0 = d + 16
	J = Fn26713(m, f)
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
	Z = Fn26714(m, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn27072(m, g, J, l1)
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
func Fn23586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn23833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	L = Fn26968(m, H<<1+h, K)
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
	W = Fn23279(m, l3, l4, c, 0, l5)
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
	U = Fn23279(m, l3, n, c, n, l5)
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
	ai = Fn23279(m, l3, e+l4, c, 0, l5)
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
	ag = Fn23279(m, l3, u, c, u, l5)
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
func Fn23902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	s = Fn26707(m, c, J+708)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn23281(m, l1, l3, s, 35, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn26714(m, s)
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
	v = Fn26707(m, c, X+452)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn23281(m, l1, b, v, 36, l4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn26714(m, v)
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
	u = Fn26707(m, c, R+388)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn23281(m, l1, b, u, 36, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn26714(m, u)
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
	ag = Fn23281(m, l1, y, B, 37, l4)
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
	ae = Fn23279(m, l1, y, o+A, 37, l4)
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
func Fn23948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	O = *(*int32)(unsafe.Add(a, uint32(r<<(uint(t)%32))+uint32(_consts[117])))
	u = 0
	v = u - q
	w = v << (uint(t) % 32)
	P = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[117])))
	Q = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[119])))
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
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[117]))))
	I = G * H
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(I)
	return b
e:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[118]))))
	i = J
	goto f
g:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[118]))))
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
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))))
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
func Fn24014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b = Fn23599(m, g, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	l = 72
	n = l2 + l
	o = Fn26707(m, b+l, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	p = 136
	q = l2 + p
	r = Fn26707(m, b+p, q)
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
	ah = Fn26714(m, r)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn26714(m, o)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn23597(m, b)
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
	ab = Fn23600(m, l2, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = ap
	ad = Fn26720(m, n, o)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn26720(m, q, r)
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
func Fn24204(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	J = Fn25785(m, c)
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
	Fn24170(m, d, g, l2, T+e, l4, l5)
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
	O = Fn26711(m, l2, l3+L, o, b, o, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn24170(m, d, 0, l2, Q+l3, l4, l5)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 24309316
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = Fn23242(m, b, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn23268(m, Y, u, b+96, l5)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn23248(m, u)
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
	ag = Fn26751(m, l2, ae+e, i, b+96, i, w)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn26714(m, b+96)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
s:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn24173(m, d, c, l2, V+e, l4, l5)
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
func Fn24428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aa, b, ab, F, ac, ad, ae, af, ag, ah, z, ai, G, aj, H int32
	var I, ak, al, am, f, J, i, j, K, e, k, l, n, c, o, L int32
	var g, an, p, A, q, h, r, ao, ap, B, aq, s, C, N, O, P int32
	var Q, R, S, T, d, U, V, W, ar, as, t, u, v, w, x, y int32
	var X, Y, at, au, Z, D, av, aw, ax, ay int32
	_, _, _, _, _ = af, ak, at, av, ax
	E = l1
	aa = m.G0
	b = aa - 128
	m.G0 = b
	ab = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(ab)
	F = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	ac = int32(uint32(E) >> 16)
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ac)
	ad = Fn26695(m, b - -64, b, 0, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(E)
	af = Fn26695(m, ad, b, 0, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	z = Fn26141(m, l2, 1, b, l3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	G = 0
	aj = *(*int32)(unsafe.Add(a, uint32(z)+8))
	H = int32(*(*int16)(unsafe.Add(a, uint32(z)+4)))
	if H < G {
		goto e
	}
	I = H >> 5
f:
	ak = Fn26753(m, b - -64, z, G, I)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < am {
		D = -1
		goto d
	}
	f = int32(*(*int16)(unsafe.Add(a, uint32(l0)+240)))
	J = 5
	i = f >> (uint(J) % 32)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b)+68)))
	e = base.I32_extend16_s(K)
	k = e >> (uint(J) % 32)
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = l0 + 236
	if K&1 != 0 {
		t = e
		u = l
		v = k
		w = f
		x = i
		y = j
		goto c
	}
	if e < 0 {
		goto g
	}
	c = k
h:
	if c < 0 {
		t = e
		u = l
		v = k
		w = f
		x = i
		y = j
		goto c
	}
	o = c & (c >> 31)
	L = c - o
	if uint32(c) < uint32(L) {
		goto i
	}
	g = L
j:
	if g == 0 {
		t = e
		u = l
		v = k
		w = f
		x = i
		y = j
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if e&2 != 0 {
		goto k
	}
	p = an
l:
	A = 0
	if f < A {
		goto m
	}
	q = i
n:
	h = -1
	if g == 0 {
		d = h
		goto b
	}
	if o < 0 {
		d = h
		goto b
	}
	if p == 0 {
		d = h
		goto b
	}
	r = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	if r&1 != 0 {
		d = h
		goto b
	}
	if g < 0 {
		goto o
	}
p:
	ap = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if r&2 != 0 {
		goto q
	}
	B = ap
r:
	aq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if r < 0 {
		goto s
	}
	s = r >> 5
t:
	if A < s {
		goto u
	}
	C = s
v:
	N = s - C
	if q < N {
		goto w
	}
	O = N
x:
	P = 0
	if P <= q {
		goto y
	}
	Q = P
z:
	R = 1
	S = Fn26957(m, B+C<<1, Q, p+o<<(uint(R)%32), g)
	a = m.M
	if S != 0 {
		goto A
	}
	T = -1
B:
	d = T
b:
	if 0 <= d {
		D = d
		goto d
	}
	U = int32(*(*int16)(unsafe.Add(a, uint32(b)+68)))
	V = 5
	W = int32(*(*int16)(unsafe.Add(a, uint32(l0)+240)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	t = U
	u = as
	v = U >> (uint(V) % 32)
	w = W
	x = W >> (uint(V) % 32)
	y = ar
c:
	X = 0
	if t < X {
		goto C
	}
	Y = v
D:
	at = Fn26753(m, n, b - -64, X, Y)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if w < 0 {
		goto E
	}
	Z = x
F:
	D = Z
d:
	av = Fn26714(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn26714(m, b - -64)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		m.G0 = b + 128
		return D
	}
a:
	return 0
e:
	I = aj
	goto f
g:
	c = l
	goto h
i:
	g = c
	goto j
k:
	p = b + 70
	goto l
m:
	q = j
	goto n
o:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(p+o<<1))))
	if ao == 0 {
		d = h
		goto b
	}
	goto p
q:
	B = l0 + 242
	goto r
s:
	s = aq
	goto t
u:
	C = A
	goto v
w:
	O = q
	goto x
y:
	Q = O
	goto z
A:
	T = (S - B) >> (uint(R) % 32)
	goto B
C:
	Y = u
	goto D
E:
	Z = y
	goto F
}
func Fn24440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	D = Fn27095(m, l0+20, e+1, l3)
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
func Fn24504(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	g = Fn25594(m, b+12, f, f, f, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = 9357320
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
	ab = Fn25590(m, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	F = Fn26851(m, E, D, b+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	G = Fn26853(m, F, 8528219, F, b+12)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = Fn26853(m, G, 8437092, G, b+12)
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
	Fn26834(m, c)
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
	Y = Fn28015(m, i, j)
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
	u = 9357320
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
	w = 9357320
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
		l = 9357320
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
	z = 9357320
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
	p = 24327688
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
	h = Fn25406(m, l0+128, l2)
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
func Fn25085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = 24309316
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
	O = Fn26959(m, l)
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
	U = Fn26714(m, c)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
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
	ab = Fn26959(m, o)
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
	ah = Fn26714(m, d)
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
	ar = Fn28009(m, E, D, q<<1)
	a = m.M
	g = base.B2i32(base.B2i32(ar == 0) != 0)
b:
	as = Fn26714(m, b+92)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn26714(m, b+156)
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
func Fn25448(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn25472(m, d)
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
	Fn25474(m, s)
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
	Fn25474(m, H)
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
func Fn25581(m *base.Module, l0 int32, l1 int32) {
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
	b = Fn25472(m, k)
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
	d = Fn28022(m, g)
	a = m.M
	if d == 0 {
		goto f
	}
	Fn24939(m, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = Fn25472(m, d+1)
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
	e = Fn28022(m, i)
	a = m.M
	if e == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn24939(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = Fn25472(m, e+1)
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
	Fn24939(m, 0)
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
	Fn24939(m, x)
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
	Fn24939(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn24939(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn24939(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn26056(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, C, i, j, k, b, l, n, D, f, o, d, g, E, F, G int32
	var H, p, q, c, r, I, J, K, L, N, O, P, Q, R, S, T int32
	var s, U, t, e, h, u, v, w, V, W, x, y, X, Y, Z, aa int32
	var ab, ac, ad, z, ae, A, af int32
	_, _ = L, Z
	B = m.G0
	m.G0 = B - 32
	C = m.G0
	if C < 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	j = i<<2 + l0
	k = 12
	b = *(*int32)(unsafe.Add(a, uint32(j+k)))
	l = l0 + k
	if b != 0 {
		goto d
	}
	n = l
e:
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	f = j + 8
	o = i
f:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 <= g {
		goto b
	}
	if D <= g {
		goto g
	}
h:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	m.T0[G].(func(*base.Module, int32, int32))(m, d, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	p = 1
	q = o - p
	if p < q {
		f = f - 4
		o = q
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	r = c - 1
	if b == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+20))
	m.T0[P].(func(*base.Module, int32, int32))(m, b, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
j:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l0+r<<1+60))))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+60))
	s = m.T0[T].(func(*base.Module, int32, int32) int32)(m, l1, R)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	if 2 <= c {
		goto k
	}
l:
	af = m.G0
	m.G0 = af + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = b + 8
	goto e
g:
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	if g <= E {
		goto b
	}
	goto h
a:
	return
i:
	I = *(*int32)(unsafe.Add(a, uint32(l0+r<<2+40)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+68))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, l1, I, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto j
k:
	t = 1
	e = c<<2 + l0 + 32
	h = c<<(uint(t)%32) + l0 + 56
	u = s
	v = c - t
m:
	w = *(*int32)(unsafe.Add(a, uint32(e-24)))
	if w == 0 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = u - W
	y = 0
o:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+68))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, l1, x, y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+60))
	z = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, l1, ab)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	A = v - 1
	if 0 < A {
		e = e - 4
		h = h - 2
		u = z
		v = A
		goto m
	}
	goto l
n:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	x = V
	y = 1
	goto o
}
func Fn26126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	t = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[120]))))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+t<<1)+uint32(_consts[121]))))
	c = l0&31 + u<<2
b:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[121]))))
	j = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[122])))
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
	p = o + 24135808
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
	r = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[121]))))
	c = l0&31 + r<<2
	goto b
i:
	if uint32(l0) < 56320 {
		goto o
	}
	i = 0
p:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+i)+uint32(_consts[121]))))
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
	w = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[123]))))
	p = w<<1 + 24135808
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
func Fn26410(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, p, q, r, s, t, e, b, u, f, v, g, w, h, x, i int32
	var y, j, z, k, A, l, B, n, C, o, D, E, F, G, c, H int32
	var I int32
	var J, K, L int64
	d = Fn26422(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q <= 0 {
		goto d
	}
e:
	return
c:
	return
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	H = *(*int32)(unsafe.Add(a, _consts[124]))
	Fn27846(m, H)
	a = m.M
	Fn26192(m, 23, 18039)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	return
d:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	J = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = L
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(r)
	Fn26561(m, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[125]))
	if e == 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if b == u {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[126]))
	if f == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if v == b {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[127]))
	if g == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if w == b {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[128]))
	if h == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if x == b {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[129]))
	if i == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if y == b {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[130]))
	if j == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if z == b {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[131]))
	if k == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if A == b {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[132]))
	if l == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if B == b {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[133]))
	if n == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if C == b {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[134]))
	if o == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if D == b {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[124]))
	Fn27846(m, E)
	a = m.M
p:
	Fn25474(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	goto e
f:
	c = 25709728
	goto a
b:
	F = *(*int32)(unsafe.Add(a, _consts[124]))
	Fn27846(m, F)
	a = m.M
	goto p
g:
	c = 25709732
	goto a
h:
	c = 25709736
	goto a
i:
	c = 25709740
	goto a
j:
	c = 25709744
	goto a
k:
	c = 25709748
	goto a
l:
	c = 25709752
	goto a
m:
	c = 25709756
	goto a
n:
	c = 25709760
	goto a
o:
	c = 25709764
	goto a
}
func Fn26591(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, G, H, t, u, o, v, w, d, I, b, J, x, y, h, z int32
	var p, K, i, j, A, f, q, e, L, c, N, B, k, C, D, r int32
	var O, l, n, E, g, s int32
	_, _ = K, O
	if uint32(l1) <= 255 {
		goto d
	}
	if uint32(l1) <= 2047 {
		goto e
	}
	if base.B2i32(l1&-8192 != 57344)&base.B2i32(55296 <= uint32(l1)) == 0 {
		goto f
	}
	if 1114111 < uint32(l1) {
		s = 0
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+848))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+828))
	L = *(*int32)(unsafe.Add(a, uint32(q+e<<2)))
	if l1 < L {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+844))
	if c <= e {
		g = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(q+c<<2-4)))
	if N <= l1 {
		g = c
		goto a
	}
	B = (e + c) >> 1
	if B == e {
		g = c
		goto a
	}
	k = B
	C = e
	D = c
h:
	r = *(*int32)(unsafe.Add(a, uint32(q+k<<2)))
	O = base.B2i32(l1 < r)
	if l1 < r {
		goto i
	}
	l = k
j:
	if l1 < r {
		goto k
	}
	n = D
l:
	E = (l + n) >> 1
	if l != E {
		k = E
		C = l
		D = n
		goto h
	}
	g = n
a:
	s = g & 1
c:
	return base.I32_extend8_s(s)
d:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1)+4)))
	return base.I32_extend8_s(F)
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0+l1&63<<2)+264))
	return base.I32_extend8_s(int32(uint32(G)>>(uint(int32(uint32(l1)>>6))%32)) & 1)
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0+int32(uint32(l1)>>4)&252)+520))
	t = int32(uint32(l1) >> 12)
	u = int32(uint32(H)>>(uint(t)%32)) & 65537
	if uint32(u) <= 1 {
		s = u
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+848))
	v = 2
	w = l0 + t<<(uint(v)%32)
	d = *(*int32)(unsafe.Add(a, uint32(w)+776))
	I = *(*int32)(unsafe.Add(a, uint32(o+d<<(uint(v)%32))))
	if l1 < I {
		goto m
	}
	b = *(*int32)(unsafe.Add(a, uint32(w+780)))
	if b <= d {
		f = b
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(o+b<<2-4)))
	if J <= l1 {
		f = b
		goto b
	}
	x = (d + b) >> 1
	if x == d {
		f = b
		goto b
	}
	y = d
	h = x
	z = b
n:
	p = *(*int32)(unsafe.Add(a, uint32(o+h<<2)))
	K = base.B2i32(l1 < p)
	if l1 < p {
		goto o
	}
	i = h
p:
	if l1 < p {
		goto q
	}
	j = z
r:
	A = (i + j) >> 1
	if i != A {
		y = i
		h = A
		z = j
		goto n
	}
	f = j
b:
	return base.I32_extend8_s(f & 1)
m:
	f = d
	goto b
o:
	i = y
	goto p
q:
	j = h
	goto r
g:
	g = e
	goto a
i:
	l = C
	goto j
k:
	n = k
	goto l
}
func Fn27334(m *base.Module, l0 int32) int32 {
	b := m.M
	var s, c, w, x, t, y, e, f, z, a, g, h, i, j, u, A int32
	var B, k, l, n, o, p, v, C, D, q, r, d int32
	s = int32(*(*int8)(unsafe.Add(b, uint32(l0))))
	c = s & 255
	if s < 0 {
		goto c
	}
	a = c
d:
	if a == 0 {
		goto e
	}
	g = -1
	if uint32(a) < 32 {
		d = g
		goto a
	}
	if 1114111 < uint32(a) {
		d = g
		goto a
	}
	if uint32(a-127) < 33 {
		d = g
		goto a
	}
	if uint32(a-918000) < 4294049469 {
		goto f
	}
	h = 0
	i = 333
g:
	j = base.I32_div_s(h+i, int32(2))
	u = j << 3
	A = *(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[135])))
	if uint32(A) < uint32(a) {
		goto h
	}
	B = *(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[136])))
	if uint32(B) <= uint32(a) {
		goto i
	}
	k = h
	l = j - 1
j:
	if k <= l {
		h = k
		i = l
		goto g
	}
	if uint32(a-262142) < 4294709506 {
		goto k
	}
	n = 0
	o = 121
l:
	p = base.I32_div_s(n+o, int32(2))
	v = p << 3
	C = *(*int32)(unsafe.Add(b, uint32(v)+uint32(_consts[137])))
	if uint32(C) < uint32(a) {
		goto m
	}
	D = *(*int32)(unsafe.Add(b, uint32(v)+uint32(_consts[138])))
	if uint32(D) <= uint32(a) {
		goto n
	}
	q = n
	r = p - 1
o:
	if q <= r {
		n = q
		o = r
		goto l
	}
	d = 1
a:
	return d
c:
	if c&224 == 192 {
		goto p
	}
	if c&240 == 224 {
		goto q
	}
	if c&248 != 240 {
		goto r
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	t = 63
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	e = 3
	f = c<<18&1835008 | x&t<<12 | y&t<<6
b:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0+e))))
	a = f | z&63
	goto d
p:
	e = 1
	f = c << 6 & 1984
	goto b
q:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	e = 2
	f = c<<12&61440 | w&63<<6
	goto b
r:
	return -1
e:
	return 0
f:
	return 1
h:
	k = j + 1
	l = i
	goto j
i:
	return 0
k:
	return 1
m:
	q = p + 1
	r = o
	goto o
n:
	return 2
}
func Fn27448(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	H = 24424736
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
	K = 24424736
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
	O = 24424736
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
func Fn27999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	J = Fn13480(m, l0, n, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if 0 <= J {
		goto d
	}
e:
	o = Fn13480(m, n, f, l2)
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
	L = Fn13480(m, l0, f, l2)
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
